<script setup lang="ts">
// 阅读区：把文档源码渲染成 HTML，并负责一切与"滚动位置"有关的事——
// 还原上次读到的位置、跳到某个标题或行、大纲的滚动跟随、页内查找。
// 需要访问文件系统的行为（打开别的文档）通过 navigate 事件交给上层，本地图片和复制走后端。
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'

import FindBar from '@/components/FindBar.vue'
import { toast } from '@/composables/useToast'
import { isDocPath, isImagePath, parentDir, resolveHref } from '@/lib/docPath'
import { renderMarkdown } from '@/lib/markdown'
import { backend, errorMessage } from '@/lib/wails'
import type { DocContent, Heading, JumpTarget } from '@/types'

const props = defineProps<{ doc: DocContent; target: JumpTarget | null }>()

const emit = defineEmits<{
  /** 请求打开（或跳转到）某个文档 */
  navigate: [path: string, anchor: string]
  /** 阅读区滚动位置变化 */
  scroll: [top: number]
  headings: [headings: Heading[]]
  'active-heading': [id: string]
  /** 第一篇文档已经渲染并定位完毕，只发一次 */
  ready: []
}>()

// 标题顶边越过阅读区顶部这么多像素后，下一级标题才算成为"当前标题"
const ACTIVE_HEADING_OFFSET = 24
// 跳转后目标与阅读区顶部保留的距离
const JUMP_OFFSET = 20
const FLASH_DURATION_MS = 1700
const FIND_HIGHLIGHT = 'mdr-find'
const FIND_ACTIVE_HIGHLIGHT = 'mdr-find-active'
const FIND_DEBOUNCE_MS = 80
// 页内查找不进入这些元素里的文字
const FIND_SKIP_TAGS = new Set(['SCRIPT', 'STYLE', 'NOSCRIPT'])

const scrollEl = ref<HTMLElement | null>(null)
const articleEl = ref<HTMLElement | null>(null)
const findOpen = ref(false)
const findQuery = ref('')
const findMatches = ref<Range[]>([])
const findIndex = ref(0)
const zoomSrc = ref('')
// 矢量图放大后铺满浮层：放大不失真，没写宽高的 SVG 也能看清
const zoomIsVector = computed(() => /\.svg(?:$|[?#])/i.test(zoomSrc.value) || /^data:image\/svg\+xml/i.test(zoomSrc.value))

// 以下几项只用于内部计算，不需要驱动界面更新，所以不用响应式
let headingTops: { id: string; top: number }[] = []
let activeHeadingId = ''
// 最近一次跳转（点大纲、点搜索结果）命中的那一节。目标到不了阅读区顶部时（文档末尾的标题、短文档），
// 在用户自己滚动之前，大纲保持高亮它，否则点了大纲里靠后的标题却看不到任何变化
let pinnedHeadingId = ''
// 上一次定位之后的滚动位置：位置没变就说明不是用户在滚
let appliedScrollTop = -1
let appliedToken = 0
let hasEmittedReady = false
let scrollRaf = 0
let findDebounce = 0
let flashTimer = 0
// 通过链接（而不是点击正文里的图片）放大查看时记下的文件路径，加载失败时好在提示里说明
let zoomPath = ''
let resizeObserver: ResizeObserver | null = null

const rendered = computed(() => renderMarkdown(props.doc.content))
const html = computed(() => rendered.value.html)
const findCount = computed(() => findMatches.value.length)

onMounted(() => {
  // 图片加载完成、字号变化等都会改变标题的位置，届时重新测量
  resizeObserver = new ResizeObserver(() => {
    headingTops = measureHeadings()
  })
  if (articleEl.value) resizeObserver.observe(articleEl.value)
  // 首次显示也要走一遍定位流程：测量标题、加载图片、还原阅读位置
  void relocate()
})

onUnmounted(() => {
  cancelAnimationFrame(scrollRaf)
  clearTimeout(findDebounce)
  clearTimeout(flashTimer)
  resizeObserver?.disconnect()
  clearFindHighlights()
})

// 文档内容与定位请求往往在同一次变更里一起更新，所以合并成一个入口：等 DOM 写入新内容后再定位
watch([html, () => props.target?.token ?? 0], () => {
  void relocate()
})

watch(findQuery, () => {
  clearTimeout(findDebounce)
  findDebounce = window.setTimeout(rebuildFindMatches, FIND_DEBOUNCE_MS)
})

watch(findOpen, (isOpen) => {
  // 重新打开时把已有的命中再画出来（关闭时已清掉高亮）
  if (isOpen) paintFindHighlights()
  else clearFindHighlights()
})

// ---------------- 定位 ----------------

async function relocate(): Promise<void> {
  await nextTick()
  const target = props.target
  const isFreshTarget = Boolean(target && target.token !== appliedToken)
  if (target && isFreshTarget) appliedToken = target.token
  headingTops = measureHeadings()
  emit('headings', rendered.value.headings)
  // 图片可能加载得很慢，不等它：先把位置定好、把界面亮出来
  void resolveImages()
  rebuildFindMatches()
  applyScroll(isFreshTarget ? target : null)
  if (!hasEmittedReady) {
    hasEmittedReady = true
    emit('ready')
  }
}

/** 按定位请求滚动：行号 > 锚点 > 记忆的滚动位置 > 顶部 */
function applyScroll(target: JumpTarget | null): void {
  const container = scrollEl.value
  if (!container) return

  let top = 0
  let jumped = false
  if (target) {
    if (typeof target.line === 'number') {
      const { element, innerOffset } = locateLine(target.line)
      if (element) {
        top = offsetOf(element) + innerOffset
        if (target.flash) flash(element)
        jumped = true
      }
    } else if (target.anchor) {
      const element = findAnchor(target.anchor)
      if (element) {
        top = offsetOf(element)
        jumped = true
      }
    } else if (typeof target.scroll === 'number') {
      top = target.scroll
    }
  }
  // 按想要到达的位置算命中了哪一节：文档末尾的目标滚不到位，但高亮的仍然应该是它
  pinnedHeadingId = jumped ? headingAt(top) : ''
  container.scrollTop = top
  appliedScrollTop = container.scrollTop
  syncScrollState()
}

/** 元素顶部相对阅读区内容顶部的位置（已留出跳转边距） */
function offsetOf(element: HTMLElement): number {
  const container = scrollEl.value
  if (!container) return 0
  return element.getBoundingClientRect().top - container.getBoundingClientRect().top + container.scrollTop - JUMP_OFFSET
}

/**
 * 找到源文件第 line 行对应的位置。
 * 普通块直接返回块本身；表格精确到某一行，代码块精确到某一行代码（用 innerOffset 表示块内的额外偏移）。
 */
function locateLine(line: number): { element: HTMLElement | null; innerOffset: number } {
  let found: HTMLElement | null = null
  // querySelectorAll 按文档顺序返回，而文档顺序恰好与源文件行号一致，
  // 所以最后一个"起始行号不超过目标行"的元素就是离目标最近的那一块
  for (const element of articleEl.value?.querySelectorAll<HTMLElement>('[data-ln]') ?? []) {
    if (Number(element.dataset.ln) > line) break
    found = element
  }
  if (!found) return { element: null, innerOffset: 0 }

  const startLine = Number(found.dataset.ln)
  if (found instanceof HTMLTableElement) {
    // 表格源码：表头一行、分隔线一行，之后才是数据行
    const rowIndex = line - startLine - 2
    const row = found.tBodies[0]?.rows[rowIndex]
    return { element: row ?? found, innerOffset: 0 }
  }
  if (found.classList.contains('mdr-code')) {
    const code = found.querySelector<HTMLElement>('pre code')
    if (code) {
      const style = getComputedStyle(code)
      const lineHeight = parseFloat(style.lineHeight) || parseFloat(style.fontSize) * 1.65
      const firstLineOffset = code.getBoundingClientRect().top - found.getBoundingClientRect().top
      return { element: found, innerOffset: firstLineOffset + (line - startLine - 1) * lineHeight }
    }
  }
  return { element: found, innerOffset: 0 }
}

function findAnchor(anchor: string): HTMLElement | null {
  const article = articleEl.value
  if (!article || !anchor) return null
  return document.getElementById(anchor) ?? null
}

/** 让目标段落闪烁一下，告诉用户"跳到的就是这里" */
function flash(element: HTMLElement): void {
  element.classList.remove('mdr-flash')
  // 强制重排，让同一个元素连续跳转时动画也能重新播放
  void element.offsetWidth
  element.classList.add('mdr-flash')
  clearTimeout(flashTimer)
  flashTimer = window.setTimeout(() => element.classList.remove('mdr-flash'), FLASH_DURATION_MS)
}

// ---------------- 滚动跟随 ----------------

function onScroll(): void {
  if (scrollRaf) return
  scrollRaf = requestAnimationFrame(() => {
    scrollRaf = 0
    syncScrollState()
  })
}

function syncScrollState(): void {
  const container = scrollEl.value
  if (!container) return
  const top = container.scrollTop
  // 滚动位置和定位后的不一样，说明是用户自己滚走了，不再保持跳转时命中的那一节
  if (pinnedHeadingId && Math.abs(top - appliedScrollTop) > 1) pinnedHeadingId = ''
  emit('scroll', top)
  const current = computeActiveHeading(top)
  if (current !== activeHeadingId) {
    activeHeadingId = current
    emit('active-heading', current)
  }
}

/** 测量每个标题相对阅读区内容顶部的位置 */
function measureHeadings(): { id: string; top: number }[] {
  const container = scrollEl.value
  if (!container) return []
  const base = container.getBoundingClientRect().top - container.scrollTop
  return rendered.value.headings.map((heading) => {
    const element = findAnchor(heading.id)
    return { id: heading.id, top: element ? element.getBoundingClientRect().top - base : 0 }
  })
}

/** 阅读位置落在哪一节：最后一个"顶边已经越过判定线"的标题 */
function headingAt(scrollTop: number): string {
  let current = ''
  for (const heading of headingTops) {
    if (heading.top - ACTIVE_HEADING_OFFSET > scrollTop) break
    current = heading.id
  }
  return current
}

/** 大纲里正在读的那一节 */
function computeActiveHeading(scrollTop: number): string {
  const current = headingAt(scrollTop)
  if (pinnedHeadingId && current !== pinnedHeadingId) {
    const indexOf = (id: string): number => headingTops.findIndex((heading) => heading.id === id)
    // 命中的那一节排在滚动位置推算出来的那一节之后（或者还在最顶部）：保持高亮它
    if (indexOf(pinnedHeadingId) > indexOf(current)) return pinnedHeadingId
    pinnedHeadingId = ''
  }
  // 刚打开、停在最顶部时还没有标题越过判定线，此时把第一个标题当作"正在读的那一节"
  return current || headingTops[0]?.id || ''
}

// ---------------- 点击处理 ----------------

async function onContentClick(event: MouseEvent): Promise<void> {
  const hit = event.target as HTMLElement | null
  const copyButton = hit?.closest<HTMLElement>('[data-copy]')
  if (copyButton) {
    await copyCode(copyButton)
    return
  }
  const image = hit?.closest('img')
  if (image?.src && !image.classList.contains('is-broken')) {
    zoomPath = ''
    zoomSrc.value = image.src
    return
  }
  const link = hit?.closest<HTMLAnchorElement>('a[href]')
  if (!link) return
  event.preventDefault()
  await followLink(link.getAttribute('href') ?? '')
}

async function copyCode(button: HTMLElement): Promise<void> {
  const code = button.closest('.mdr-code')?.querySelector('pre code')?.textContent ?? ''
  let label = '已复制'
  try {
    await backend.copyText(code)
  } catch (error) {
    label = '复制失败'
    toast(`复制失败：${errorMessage(error)}`, 'error')
  }
  // 按钮可能随文档切换被替换掉，所以只短暂改一下文字，不依赖它一定还在
  button.textContent = label
  window.setTimeout(() => {
    button.textContent = '复制'
  }, 1500)
}

async function followLink(href: string): Promise<void> {
  if (!href) return
  if (/^(https?:|mailto:)/i.test(href)) {
    // 外部链接交给系统浏览器；链接被后端拒绝或系统打不开时给出提示，而不是毫无反应
    try {
      await backend.openURL(href)
    } catch (error) {
      toast(`无法打开链接：${errorMessage(error)}`, 'error')
    }
    return
  }
  const { path, anchor } = resolveHref(href, parentDir(props.doc.path))
  // 页内锚点，或者指向工作区里另一篇 Markdown 的链接：交给上层处理
  if (href.startsWith('#') || isDocPath(path)) {
    emit('navigate', path || props.doc.path, anchor)
    return
  }
  if (!path) {
    toast('这个链接无法在阅读器里打开')
    return
  }
  // 指向图片的链接（架构图、截图等）：在阅读器里放大查看，不必跳到别的程序
  if (isImagePath(path)) {
    zoomPath = path
    zoomSrc.value = localFileUrl(path)
    return
  }
  // 工作区里的其它文件（PDF、压缩包等）：用系统默认程序打开
  try {
    await backend.openExternal(path)
  } catch (error) {
    toast(errorMessage(error), 'error')
  }
}

// ---------------- 图片 ----------------

/** 文档里的本地图片改成从后端的资源通道加载；加载失败时走 IPC 兜底 */
async function resolveImages(): Promise<void> {
  const article = articleEl.value
  if (!article) return
  const docDir = parentDir(props.doc.path)
  await Promise.all(
    Array.from(article.querySelectorAll('img'), (image) => loadLocalImage(image, docDir)),
  )
}

async function loadLocalImage(image: HTMLImageElement, docDir: string): Promise<void> {
  // 同一篇文档内反复跳转时元素会被复用，已经处理过的图片不再重新加载
  if (image.dataset.local === '1') return
  image.dataset.local = '1'
  const source = image.getAttribute('src') ?? ''
  // 网络图片、data URL 保持原样
  if (!source || /^(data:|https?:|blob:)/i.test(source)) return
  const { path } = resolveHref(source, docDir)
  if (!path) return

  image.src = localFileUrl(path)
  if (await decodeImage(image)) return
  try {
    image.src = await backend.readImage(path)
    if (await decodeImage(image)) return
  } catch {
    // 两条通道都读不到，按图片缺失处理
  }
  image.classList.add('is-broken')
  image.title = `图片不存在：${path}`
}

function localFileUrl(path: string): string {
  return `/__local/${path.split('/').map(encodeURIComponent).join('/')}`
}

/** 放大查看的图片加载失败（文件不存在或不完整）：收起浮层并说明是哪个文件 */
function onLightboxError(): void {
  zoomSrc.value = ''
  if (zoomPath) toast(`图片打不开：${zoomPath}`, 'error')
}

/** 等图片加载结束；成功返回 true，加载失败返回 false */
function decodeImage(image: HTMLImageElement): Promise<boolean> {
  return new Promise((resolve) => {
    const settle = (): void => resolve(image.naturalWidth > 0)
    const listen = (): void => {
      image.onload = settle
      image.onerror = () => resolve(false)
    }
    if (!image.complete) {
      listen()
      return
    }
    // 刚设置 src 时 complete 可能还是上一张图留下的 true，等一帧再判断
    requestAnimationFrame(() => (image.complete ? settle() : listen()))
  })
}

// ---------------- 页内查找 ----------------

/** 把选中的文字作为初始关键词并打开查找条 */
function openFind(): void {
  const selected = (window.getSelection()?.toString() ?? '').trim()
  if (selected && selected.length <= 100) findQuery.value = selected
  findOpen.value = true
}

function collectMatches(root: HTMLElement, query: string): Range[] {
  const ranges: Range[] = []
  const needle = query.toLowerCase()
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
    acceptNode: (node: Node) =>
      FIND_SKIP_TAGS.has(node.parentElement?.tagName ?? '') ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT,
  })
  let node: Text | null
  while ((node = walker.nextNode() as Text | null)) {
    const text = node.data.toLowerCase()
    // 个别字符转小写后长度会变（例如 İ），这类文本节点退回区分大小写匹配，保证下标不错位
    const searchable = text.length === node.data.length ? text : node.data
    const keyword = searchable === text ? needle : query
    let from = 0
    for (let at = searchable.indexOf(keyword, from); at !== -1; at = searchable.indexOf(keyword, from)) {
      const range = document.createRange()
      range.setStart(node, at)
      range.setEnd(node, at + query.length)
      ranges.push(range)
      from = at + query.length
    }
  }
  return ranges
}

function rebuildFindMatches(): void {
  const article = articleEl.value
  const query = findQuery.value
  findMatches.value = article && query ? collectMatches(article, query) : []
  findIndex.value = 0
  paintFindHighlights()
  // 关键词变化后先滚到第一处命中，让用户马上看到结果在哪
  if (findMatches.value[0]) scrollToRange(findMatches.value[0])
}

function highlightRegistry(): HighlightRegistryLike | undefined {
  return (CSS as unknown as { highlights?: HighlightRegistryLike }).highlights
}

function paintFindHighlights(): void {
  const registry = highlightRegistry()
  const HighlightCtor = (globalThis as unknown as { Highlight?: new () => HighlightLike }).Highlight
  if (!registry || !HighlightCtor) return
  if (!findMatches.value.length) {
    clearFindHighlights()
    return
  }
  const all = new HighlightCtor()
  findMatches.value.forEach((range) => all.add(range))
  // 分开逐个 add 而不是展开传参：命中数上万时会超过函数实参个数上限
  registry.set(FIND_HIGHLIGHT, all)
  registry.set(FIND_ACTIVE_HIGHLIGHT, new HighlightCtor().add(findMatches.value[findIndex.value]))
}

function clearFindHighlights(): void {
  const registry = highlightRegistry()
  if (!registry) return
  registry.delete(FIND_HIGHLIGHT)
  registry.delete(FIND_ACTIVE_HIGHLIGHT)
}

function stepFind(delta: number): void {
  const total = findMatches.value.length
  if (!total) return
  findIndex.value = (findIndex.value + delta + total) % total
  paintFindHighlights()
  scrollToRange(findMatches.value[findIndex.value])
}

/** 把某处命中滚到阅读区大约三分之一高度的位置 */
function scrollToRange(range: Range): void {
  const container = scrollEl.value
  const rect = range.getClientRects()[0]
  if (!container || !rect) return
  container.scrollTo({
    top: container.scrollTop + rect.top - container.getBoundingClientRect().top - container.clientHeight * 0.3,
    behavior: 'smooth',
  })
}

// CSS Custom Highlight API 在 TS 的 DOM 类型库里声明不全，这里只声明用到的部分
interface HighlightLike {
  add(range: Range): HighlightLike
}
interface HighlightRegistryLike {
  set(name: string, highlight: HighlightLike): void
  delete(name: string): void
}

defineExpose({ openFind })
</script>
<template>
  <div class="doc-view">
    <div ref="scrollEl" class="doc-view__scroll" @scroll.passive="onScroll" @click="onContentClick">
      <article ref="articleEl" class="markdown-body" v-html="html"></article>
    </div>
    <FindBar
      v-model:open="findOpen"
      v-model:query="findQuery"
      :count="findCount"
      :current="findIndex + 1"
      @next="stepFind(1)"
      @prev="stepFind(-1)"
    />
    <Teleport to="body">
      <div v-if="zoomSrc" class="doc-view__lightbox" title="点击任意位置关闭" @click="zoomSrc = ''">
        <img :src="zoomSrc" alt="" :class="{ 'is-vector': zoomIsVector }" @error="onLightboxError" />
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.doc-view {
  position: relative;
  height: 100%;
  background: var(--mdr-bg);
}

.doc-view__scroll {
  position: absolute;
  inset: 0;
  overflow-x: hidden;
  overflow-y: auto;
  /* 作为尺寸容器，正文里的 cq 单位相对阅读区（而不是整个窗口）的高度计算 */
  container-type: size;
}

.markdown-body {
  padding: 36px 48px 120px;
}

.doc-view__lightbox {
  position: fixed;
  inset: 0;
  z-index: 130;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--mdr-overlay);
  cursor: zoom-out;
}

.doc-view__lightbox img {
  max-width: 92vw;
  max-height: 92vh;
  border-radius: 6px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.4);
}

.doc-view__lightbox img.is-vector {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
</style>

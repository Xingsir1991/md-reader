// 工作区状态中心（整个应用只有这一份）：当前打开的文件夹、目录树、正在阅读的文档、前进后退历史。
// 所有与后端的读写都从这里发出，组件只读状态、调方法。

import { computed, reactive, ref, watch } from 'vue'

import { baseName, parentDir } from '@/lib/docPath'
import { backend, errorMessage, windowApi } from '@/lib/wails'
import { toast } from '@/composables/useToast'
import type { DocContent, FlatDoc, JumpTarget, OpenedWorkspace, RecentItem, TreeNode } from '@/types'

export interface OpenDocOptions {
  /** 打开后跳到这一行（全文搜索用） */
  line?: number
  /** 打开后跳到这个锚点 */
  anchor?: string
  /** 打开后还原到这个滚动位置（前进后退时用） */
  scroll?: number
  /** 定位后是否让目标段落闪烁 */
  flash?: boolean
  /**
   * push：把当前文档压入后退历史（默认）；traverse：前进后退时不改历史；
   * none：不记历史；replace：不保留之前的文档（切换工作区时用）
   */
  history?: 'push' | 'traverse' | 'none' | 'replace'
  /** 已经读好的内容；给了就不再向后端读取 */
  content?: DocContent
}

interface HistoryEntry {
  path: string
  scroll: number
}

const MAX_HISTORY = 50
// 窗口重新获得焦点时，目录树距上次扫描超过这么久就静默刷新一次
const TREE_STALE_MS = 5000
const expandedKey = (root: string): string => `md-reader:expanded:${root}`

const state = reactive({
  /** 当前工作区根目录的绝对路径；为空表示还没打开文件夹 */
  root: '',
  tree: null as TreeNode | null,
  docCount: 0,
  /** 正在阅读的文档 */
  doc: null as DocContent | null,
  loading: false,
  /** 最新的一次定位请求，DocView 据此决定渲染后的滚动位置 */
  target: null as JumpTarget | null,
  /** 阅读区当前滚动位置，由 DocView 实时汇报 */
  scrollTop: 0,
  /** 上次扫描目录树的时间戳 */
  scannedAt: 0,
})

const recent = ref<RecentItem[]>([])
/** 展开状态的目录（相对路径） */
const expanded = reactive(new Set<string>())
const backStack = ref<HistoryEntry[]>([])
const forwardStack = ref<HistoryEntry[]>([])
/** 每篇文档上次读到的位置 */
const scrollMemory = new Map<string, number>()

let targetToken = 0
let openSequence = 0

const allDocs = computed<FlatDoc[]>(() => {
  const docs: FlatDoc[] = []
  const walk = (node: TreeNode, dir: string): void => {
    for (const child of node.children ?? []) {
      if (child.isDir) walk(child, child.path)
      else docs.push({ path: child.path, name: child.name, dir })
    }
  }
  if (state.tree) walk(state.tree, '')
  return docs
})

const canGoBack = computed(() => backStack.value.length > 0)
const canGoForward = computed(() => forwardStack.value.length > 0)
const docTitle = computed(() => (state.doc ? baseName(state.doc.path) : ''))

// 每读完一篇文档，窗口标题跟着换成"文档名 - 应用名"
watch(docTitle, (title) => {
  windowApi.setTitle(title ? `${title} - MD 阅读器` : 'MD 阅读器')
})

// 展开状态按工作区分别记在 localStorage 里，下次打开同一个文件夹时保持原样
watch(expanded, () => {
  if (!state.root) return
  try {
    localStorage.setItem(expandedKey(state.root), JSON.stringify([...expanded]))
  } catch {
    // 存不下就下次回到默认展开状态，不影响使用
  }
})

function loadExpanded(): void {
  expanded.clear()
  try {
    const saved = JSON.parse(localStorage.getItem(expandedKey(state.root)) ?? '[]') as unknown
    if (Array.isArray(saved)) {
      saved.forEach((path) => {
        if (typeof path === 'string') expanded.add(path)
      })
    }
  } catch {
    // 记录损坏时从全部收起的状态开始
  }
}

function applyWorkspace(opened: OpenedWorkspace): void {
  state.root = opened.root
  state.tree = opened.tree
  state.docCount = opened.docCount
  state.scannedAt = Date.now()
  loadExpanded()
}

async function syncRecent(): Promise<void> {
  try {
    recent.value = (await backend.bootstrap()).recent ?? []
  } catch {
    // 最近列表只是辅助信息，拿不到不影响使用
  }
}

/** 记下当前文档读到了哪里，下次回到这篇时接着读 */
function rememberScroll(): void {
  if (state.doc) scrollMemory.set(state.doc.path, state.scrollTop)
}

/** 保证正在阅读的文档在目录树里可见：它所在的所有目录层级都展开 */
function expandTo(path: string): void {
  let dir = ''
  for (const part of parentDir(path).split('/').filter(Boolean)) {
    dir = dir ? `${dir}/${part}` : part
    expanded.add(dir)
  }
}

/** 工作区扫描完成后收尾：应用目录树、刷新最近列表、回到上次读到的文档，并清空阅读历史 */
async function restoreWorkspace(opened: OpenedWorkspace): Promise<void> {
  applyWorkspace(opened)
  await syncRecent()
  backStack.value = []
  forwardStack.value = []
  // 先清掉旧工作区的文档：万一上次读的那篇加载失败，阅读区不会残留别的文件夹的内容
  state.doc = null
  state.target = null
  if (opened.lastDoc) await openDoc(opened.lastDoc, { history: 'none' })
}

async function openWorkspace(dir: string): Promise<void> {
  rememberScroll()
  await restoreWorkspace(await backend.openWorkspace(dir))
}

// 选择框弹出前的零点几秒里界面毫无反应，用户容易以为没点上而再点一次；
// 不拦的话第二次触发会排在后面，等第一个对话框关掉后紧接着再弹出一个，选好的文件夹又被换掉
let pickingWorkspace = false

async function pickWorkspace(): Promise<void> {
  if (pickingWorkspace) return
  pickingWorkspace = true
  try {
    const opened = await backend.pickWorkspace()
    // 用户取消了选择
    if (opened) await restoreWorkspace(opened)
  } catch (error) {
    toast(`打不开文件夹：${errorMessage(error)}`, 'error')
  } finally {
    pickingWorkspace = false
  }
}

/** 从最近列表里重新打开一个文件夹；打不开时给出提示 */
async function openRecentWorkspace(dir: string): Promise<void> {
  try {
    await openWorkspace(dir)
  } catch (error) {
    toast(`打不开文件夹：${errorMessage(error)}`, 'error')
  }
}

/** 重新扫描目录树（新建、删除、改名文档之后） */
async function refreshTree(): Promise<void> {
  if (!state.root) return
  const root = state.root
  const opened = await backend.getTree()
  // 扫描期间切换了工作区：拿回来的是上一个文件夹的目录树，不能盖到新工作区上。
  // 选完文件夹对话框关闭时窗口会重新获得焦点并触发这里的刷新，正好撞上切换
  if (state.root !== root) return
  state.tree = opened.tree
  state.docCount = opened.docCount
  state.scannedAt = Date.now()
}

/** 窗口重新获得焦点时调用：目录树太久没扫描就悄悄刷新，让外部的改动自动显示出来 */
async function refreshTreeIfStale(): Promise<void> {
  if (!state.root || Date.now() - state.scannedAt < TREE_STALE_MS) return
  try {
    await refreshTree()
  } catch {
    // 静默刷新失败不打扰用户，手动刷新时会给出提示
  }
}

async function openDoc(path: string, options: OpenDocOptions = {}): Promise<void> {
  const history = options.history ?? 'push'
  const sameDoc = state.doc?.path === path && !options.content
  if (!sameDoc && state.doc) {
    rememberScroll()
    if (history === 'push') {
      backStack.value.push({ path: state.doc.path, scroll: state.scrollTop })
      if (backStack.value.length > MAX_HISTORY) backStack.value.shift()
      forwardStack.value = []
    }
  }
  expandTo(path)

  // 同一篇文档只是换个位置（点大纲、页内锚点、全文搜索跳转）：不重新读取，直接定位
  if (sameDoc) {
    state.target = {
      token: ++targetToken,
      line: options.line,
      anchor: options.anchor,
      scroll: options.scroll,
      flash: options.flash,
    }
    return
  }

  const sequence = ++openSequence
  state.loading = true
  try {
    const doc = options.content ?? (await backend.readDoc(path))
    // 读取期间用户又打开了别的文档，这次的结果作废
    if (sequence !== openSequence) return
    state.doc = doc
    state.target = {
      token: ++targetToken,
      line: options.line,
      anchor: options.anchor,
      scroll: options.scroll ?? scrollMemory.get(path),
      flash: options.flash,
    }
  } catch (error) {
    if (sequence === openSequence) toast(`打不开文档：${errorMessage(error)}`, 'error')
  } finally {
    if (sequence === openSequence) state.loading = false
  }
}

/**
 * 打开一个路径（把文件拖进窗口、命令行参数、程序已在运行时再次双击图标都会走到这里）：
 * 是文件夹就切换工作区；是文档且在当前工作区内就只切换文档，否则以它所在的目录为工作区
 */
async function openPath(target: string): Promise<void> {
  rememberScroll()
  const result = await backend.openPath(target)
  if (result.workspace) {
    applyWorkspace(result.workspace)
    await syncRecent()
    backStack.value = []
    forwardStack.value = []
    if (!result.doc) state.doc = null
    state.target = null
  }
  if (result.doc) await openDoc(result.doc.path, { content: result.doc, history: 'push' })
}

/** 跳到当前文档的某个标题 */
function jumpToAnchor(anchor: string): void {
  state.target = { token: ++targetToken, anchor }
}

/** 跳到当前文档的某一行，并让目标段落闪烁 */
function jumpToLine(line: number): void {
  state.target = { token: ++targetToken, line, flash: true }
}

/** 正在阅读的文档被外部程序改写后重新读取，并保持阅读位置 */
async function reloadDoc(): Promise<void> {
  const current = state.doc
  if (!current) return
  try {
    const doc = await backend.readDoc(current.path)
    state.doc = doc
    state.target = { token: ++targetToken, scroll: state.scrollTop }
  } catch {
    // 通知到达时文件可能又被删了，忽略即可
  }
}

function goBack(): void {
  const entry = backStack.value.pop()
  if (!entry || !state.doc) return
  forwardStack.value.push({ path: state.doc.path, scroll: state.scrollTop })
  void openDoc(entry.path, { history: 'traverse', scroll: entry.scroll })
}

function goForward(): void {
  const entry = forwardStack.value.pop()
  if (!entry || !state.doc) return
  backStack.value.push({ path: state.doc.path, scroll: state.scrollTop })
  void openDoc(entry.path, { history: 'traverse', scroll: entry.scroll })
}

function toggleDir(path: string): void {
  if (expanded.has(path)) expanded.delete(path)
  else expanded.add(path)
}

/** 应用启动时调用：恢复上次打开的工作区和文档，或者打开命令行参数指定的路径 */
async function bootstrap(): Promise<void> {
  try {
    const info = await backend.bootstrap()
    recent.value = info.recent ?? []
    if (info.startupPath) {
      await openPath(info.startupPath)
      return
    }
    if (!info.workspace) return
    await restoreWorkspace(await backend.openWorkspace(info.workspace))
  } catch (error) {
    toast(`恢复上次的文件夹失败：${errorMessage(error)}`, 'error')
  }
}

export function useWorkspace() {
  return {
    state,
    recent,
    expanded,
    allDocs,
    canGoBack,
    canGoForward,
    docTitle,
    bootstrap,
    pickWorkspace,
    openRecentWorkspace,
    openPath,
    openDoc,
    refreshTree,
    refreshTreeIfStale,
    reloadDoc,
    jumpToAnchor,
    jumpToLine,
    goBack,
    goForward,
    toggleDir,
  }
}

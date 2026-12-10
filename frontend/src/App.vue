<script setup lang="ts">
// 应用外壳：负责整体布局（顶栏 / 文件树 / 阅读区 / 右侧面板 / 状态栏），
// 以及全局快捷键、文件拖放、Go 事件订阅。业务状态在 composables 里，这里只做编排。
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import DocView from '@/components/DocView.vue'
import FileTree from '@/components/FileTree.vue'
import OutlinePanel from '@/components/OutlinePanel.vue'
import QuickOpen from '@/components/QuickOpen.vue'
import SearchPanel from '@/components/SearchPanel.vue'
import StatusBar from '@/components/StatusBar.vue'
import TitleBar from '@/components/TitleBar.vue'
import ToastHost from '@/components/ToastHost.vue'
import WelcomeScreen from '@/components/WelcomeScreen.vue'
import { backend, errorMessage, onEvent, onFileDrop, windowApi } from '@/lib/wails'
import { toast } from '@/composables/useToast'
import { useSettings } from '@/composables/useSettings'
import { useWorkspace } from '@/composables/useWorkspace'
import type { Heading } from '@/types'

const {
  settings,
  isDark,
  initSettings,
  disposeSettings,
  zoomFont,
  resetFont,
  setSidebarWidth,
  setRightWidth,
  setRightPanel,
} = useSettings()
const workspace = useWorkspace()
const { state, recent, allDocs, canGoBack, canGoForward } = workspace

const docViewRef = ref<InstanceType<typeof DocView> | null>(null)
const searchPanelRef = ref<InstanceType<typeof SearchPanel> | null>(null)
const headings = ref<Heading[]>([])
const activeHeadingId = ref('')
const quickOpenVisible = ref(false)
const dragOver = ref(false)

// 拖拽进入与离开总是成对出现，但会在子元素之间反复触发，用计数器判断"是否真的离开了窗口"
let dragDepth = 0
// 各类订阅的取消函数，卸载时逐个调用
const cleanups: (() => void)[] = []

const sidebarStyle = computed(() => ({ width: `${settings.sidebarWidth}px` }))
const asideStyle = computed(() => ({ width: `${settings.rightWidth}px` }))

// 文档关掉后大纲不应该还留着上一篇的标题
watch(
  () => state.doc,
  (doc) => {
    if (!doc) {
      headings.value = []
      activeHeadingId.value = ''
    }
  },
)

async function openPath(target: string): Promise<void> {
  try {
    await workspace.openPath(target)
  } catch (error) {
    toast(`无法打开：${errorMessage(error)}`, 'error')
  }
}

/** 在资源管理器里定位到当前工作区文件夹（空路径即工作区根目录） */
async function revealWorkspace(): Promise<void> {
  try {
    await backend.revealInExplorer('')
  } catch (error) {
    toast(`打开资源管理器失败：${errorMessage(error)}`, 'error')
  }
}

/** 首屏内容就绪后通知 Go 把窗口显示出来；窗口启动时是隐藏的，这样用户不会看到空页面闪一下 */
let uiReadyNotified = false
function notifyUIReady(): void {
  if (uiReadyNotified) return
  uiReadyNotified = true
  // 通知失败也没关系：Go 侧有兜底定时器，到时间一样会把窗口显示出来
  void backend.markUIReady().catch(() => {})
}

/** 回到窗口时目录树可能已经过时（在外面新建或删除了文档），太久没扫描就刷新一次 */
function onFocus(): void {
  void workspace.refreshTreeIfStale()
}

/** 焦点是否在文本输入控件里：这时全局快捷键一律不响应，避免和打字冲突 */
function isTypingTarget(target: EventTarget | null): boolean {
  const element = target as HTMLElement | null
  if (!element) return false
  return element.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(element.tagName)
}

function onKeydown(event: KeyboardEvent): void {
  const mod = event.ctrlKey || event.metaKey
  const key = event.key.toLowerCase()

  if (isTypingTarget(event.target)) {
    // 输入框里只保留 Ctrl+F：把焦点挪到页内查找条
    if (mod && !event.shiftKey && key === 'f') {
      event.preventDefault()
      docViewRef.value?.openFind()
    }
    return
  }

  if (mod) {
    if (key === 'k' || key === 'p') {
      event.preventDefault()
      quickOpenVisible.value = true
    } else if (key === 'f') {
      event.preventDefault()
      if (event.shiftKey) focusSearchPanel()
      else docViewRef.value?.openFind()
    } else if (key === 'b') {
      event.preventDefault()
      settings.sidebarVisible = !settings.sidebarVisible
    } else if (key === 'o') {
      event.preventDefault()
      if (event.shiftKey) setRightPanel('outline')
      else void workspace.pickWorkspace()
    } else if (key === '=' || key === '+') {
      event.preventDefault()
      zoomFont(1)
    } else if (key === '-') {
      event.preventDefault()
      zoomFont(-1)
    } else if (key === '0') {
      event.preventDefault()
      resetFont()
    }
    return
  }

  if (event.key === 'F5') {
    event.preventDefault()
    void refreshTree()
  } else if (event.key === 'F11') {
    event.preventDefault()
    toggleFullscreen()
  } else if (event.key === 'ArrowLeft' && event.altKey) {
    event.preventDefault()
    workspace.goBack()
  } else if (event.key === 'ArrowRight' && event.altKey) {
    event.preventDefault()
    workspace.goForward()
  }
}

async function refreshTree(): Promise<void> {
  try {
    await workspace.refreshTree()
  } catch (error) {
    toast(`刷新目录树失败：${errorMessage(error)}`, 'error')
  }
}

async function toggleFullscreen(): Promise<void> {
  // 每次都问运行时要真实状态而不是自己记：用户按 Esc 退出全屏时应用收不到通知
  try {
    if (await windowApi.isFullscreen()) windowApi.exitFullscreen()
    else windowApi.enterFullscreen()
  } catch {
    toast('无法切换全屏', 'error')
  }
}

/** 全文搜索：面板没开着就打开；已经开着时把焦点送回搜索框，而不是把它收起来 */
function focusSearchPanel(): void {
  if (settings.rightPanel === 'search') searchPanelRef.value?.focusInput()
  else setRightPanel('search')
}

/** 鼠标侧键：3 是后退，4 是前进 */
function onMouseUp(event: MouseEvent): void {
  if (event.button === 3) {
    event.preventDefault()
    workspace.goBack()
  } else if (event.button === 4) {
    event.preventDefault()
    workspace.goForward()
  }
}

function isFileDrag(event: DragEvent): boolean {
  return Array.from(event.dataTransfer?.types ?? []).includes('Files')
}

function onDragEnter(event: DragEvent): void {
  if (!isFileDrag(event)) return
  dragDepth++
  dragOver.value = true
}

function onDragLeave(event: DragEvent): void {
  if (!isFileDrag(event)) return
  dragDepth = Math.max(0, dragDepth - 1)
  if (dragDepth === 0) dragOver.value = false
}

function onDrop(event: DragEvent): void {
  if (!isFileDrag(event)) return
  dragDepth = 0
  dragOver.value = false
  // 具体拖进来的是哪个路径由 onFileDrop 的回调给出
}

/** 按住分隔条拖动，调整左侧文件树或右侧面板的宽度 */
function startResize(target: 'sidebar' | 'right', event: MouseEvent): void {
  const startX = event.clientX
  const startWidth = target === 'sidebar' ? settings.sidebarWidth : settings.rightWidth
  // 右侧面板是往左拖才变宽
  const direction = target === 'sidebar' ? 1 : -1
  document.body.style.cursor = 'col-resize'

  const onMove = (move: MouseEvent): void => {
    const width = startWidth + (move.clientX - startX) * direction
    if (target === 'sidebar') setSidebarWidth(width)
    else setRightWidth(width)
  }
  const onUp = (): void => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
    document.body.style.cursor = ''
  }
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

onMounted(() => {
  initSettings()
  // 没有打开文档时（欢迎页 / 空状态），启动流程走完、界面画出来就算首屏就绪；
  // 有文档时由 DocView 在渲染并定位完第一篇后更早触发
  void workspace.bootstrap().then(async () => {
    await nextTick()
    notifyUIReady()
  })

  window.addEventListener('keydown', onKeydown)
  window.addEventListener('mouseup', onMouseUp)
  window.addEventListener('dragenter', onDragEnter)
  window.addEventListener('dragleave', onDragLeave)
  window.addEventListener('drop', onDrop)
  // 回到窗口时目录树可能已经过时（在外面新建或删除了文档）
  window.addEventListener('focus', onFocus)

  cleanups.push(
    onFileDrop((paths) => {
      const first = paths[0]
      if (first) void openPath(first)
    }),
    // 正在阅读的文档被外部改写：保持阅读位置重新加载
    onEvent<string>('doc:changed', (path) => {
      if (path === state.doc?.path) void workspace.reloadDoc()
    }),
    onEvent<string>('doc:deleted', (path) => {
      if (path === state.doc?.path) {
        toast('这篇文档已被删除，现在显示的是最后一次读到的内容', 'error')
      }
    }),
    // 程序已在运行时又用"打开方式"或双击打开了一个文档
    onEvent<string>('open-path', (path) => {
      if (path) void openPath(path)
    }),
  )
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('mouseup', onMouseUp)
  window.removeEventListener('dragenter', onDragEnter)
  window.removeEventListener('dragleave', onDragLeave)
  window.removeEventListener('drop', onDrop)
  window.removeEventListener('focus', onFocus)
  cleanups.forEach((cleanup) => cleanup())
  cleanups.length = 0
  disposeSettings()
})
</script>

<template>
  <div class="app">
    <TitleBar
      v-if="state.root"
      :root="state.root"
      :recent="recent"
      :can-go-back="canGoBack"
      :can-go-forward="canGoForward"
      :theme="settings.theme"
      :is-dark="isDark"
      :font-size="settings.fontSize"
      :serif="settings.serif"
      :width="settings.width"
      :sidebar-visible="settings.sidebarVisible"
      :right-panel="settings.rightPanel"
      @back="workspace.goBack()"
      @forward="workspace.goForward()"
      @toggle-sidebar="settings.sidebarVisible = !settings.sidebarVisible"
      @pick-workspace="workspace.pickWorkspace()"
      @open-recent="workspace.openRecentWorkspace($event)"
      @reveal-workspace="revealWorkspace"
      @find="docViewRef?.openFind()"
      @toggle-search="setRightPanel('search')"
      @quick-open="quickOpenVisible = true"
      @toggle-outline="setRightPanel('outline')"
      @toggle-fullscreen="toggleFullscreen"
      @zoom="zoomFont($event)"
      @reset-font="resetFont()"
      @update:theme="settings.theme = $event"
      @update:serif="settings.serif = $event"
      @update:width="settings.width = $event"
    />

    <div class="app__body">
      <aside v-show="state.root && settings.sidebarVisible" class="app__sidebar" :style="sidebarStyle">
        <FileTree v-if="state.root" />
      </aside>
      <div
        v-if="state.root && settings.sidebarVisible"
        class="app__resizer"
        title="拖动调整宽度"
        @mousedown.prevent="startResize('sidebar', $event)"
      />

      <main class="app__main">
        <WelcomeScreen
          v-if="!state.root"
          :recent="recent"
          @pick="workspace.pickWorkspace()"
          @open-recent="workspace.openRecentWorkspace($event)"
        />
        <DocView
          v-else-if="state.doc"
          ref="docViewRef"
          :doc="state.doc"
          :target="state.target"
          @navigate="(path, anchor) => workspace.openDoc(path, { anchor })"
          @scroll="state.scrollTop = $event"
          @headings="headings = $event"
          @active-heading="activeHeadingId = $event"
          @ready="notifyUIReady"
        />
        <div v-else class="app__empty">
          <AppIcon name="book-open" :size="42" />
          <p class="app__empty-title">从左侧选一篇文档开始阅读</p>
          <ul class="app__shortcuts">
            <li><span class="app__keys"><kbd>Ctrl</kbd>+<kbd>K</kbd></span><span>快速打开（按文件名模糊搜索）</span></li>
            <li>
              <span class="app__keys"><kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>F</kbd></span><span>在所有文档里全文搜索</span>
            </li>
            <li><span class="app__keys"><kbd>Ctrl</kbd>+<kbd>F</kbd></span><span>在当前文档里查找</span></li>
            <li>
              <span class="app__keys"><kbd>Alt</kbd>+<kbd>←</kbd> / <kbd>Alt</kbd>+<kbd>→</kbd></span><span>后退 / 前进</span>
            </li>
            <li><span class="app__keys"><kbd>Ctrl</kbd>+<kbd>B</kbd></span><span>显示 / 隐藏文件树</span></li>
            <li>
              <span class="app__keys"><kbd>Ctrl</kbd>+<kbd>=</kbd> / <kbd>Ctrl</kbd>+<kbd>-</kbd></span><span>增大 / 减小字号</span>
            </li>
          </ul>
        </div>
      </main>

      <template v-if="state.root && settings.rightPanel !== 'hidden'">
        <div class="app__resizer" title="拖动调整宽度" @mousedown.prevent="startResize('right', $event)" />
        <aside class="app__aside" :style="asideStyle">
          <OutlinePanel
            v-if="settings.rightPanel === 'outline'"
            :headings="headings"
            :active-id="activeHeadingId"
            @select="workspace.jumpToAnchor($event)"
            @close="settings.rightPanel = 'hidden'"
          />
          <SearchPanel
            v-else
            ref="searchPanelRef"
            :visible="settings.rightPanel === 'search'"
            @select="(path, line) => workspace.openDoc(path, { line, flash: true })"
            @close="settings.rightPanel = 'hidden'"
          />
        </aside>
      </template>
    </div>

    <StatusBar class="app__status" :doc="state.doc" :loading="state.loading" />

    <QuickOpen v-model:open="quickOpenVisible" :docs="allDocs" @select="workspace.openDoc($event)" />
    <div v-if="dragOver" class="app__drop-overlay">
      <div class="app__drop-hint">松开，在这里打开</div>
    </div>
    <ToastHost />
  </div>
</template>

<style scoped>
.app {
  display: grid;
  grid-template-rows: auto 1fr auto;
  height: 100vh;
  background: var(--mdr-bg);
}

.app__body {
  /* 欢迎页没有顶栏，不能靠自动排位：显式放在第二行，正文才会占满剩余空间 */
  grid-row: 2;
  display: flex;
  min-height: 0;
}

.app__status {
  grid-row: 3;
}

.app__sidebar {
  flex: none;
  min-width: 0;
  overflow: hidden;
}

.app__aside {
  flex: none;
  min-width: 0;
  overflow: hidden;
}

.app__resizer {
  flex: none;
  width: 5px;
  margin-left: -2px;
  cursor: col-resize;
}

.app__resizer:hover {
  background: var(--mdr-accent-soft);
}

.app__main {
  position: relative;
  flex: 1;
  min-width: 0;
}

.app__empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  padding: 24px;
  overflow-y: auto;
  color: var(--mdr-text-tertiary);
}

.app__empty-title {
  margin: 14px 0 26px;
  color: var(--mdr-text-secondary);
  font-size: 15px;
}

.app__shortcuts {
  display: grid;
  gap: 10px;
  margin: 0;
  padding: 0;
  font-size: 12.5px;
  list-style: none;
}

.app__shortcuts li {
  display: grid;
  grid-template-columns: 190px auto;
  align-items: center;
  gap: 16px;
}

/* 按键组合整体占第一列：直接写进 li 的话每个按键都会成为网格的一个子项，被拆成好几行 */
.app__keys {
  white-space: nowrap;
}

.app__shortcuts kbd {
  margin-right: 2px;
}

/* 拖放提示层不拦截鼠标事件，松开时的 drop 仍然落在底下的内容上 */
.app__drop-overlay {
  position: fixed;
  inset: 0;
  z-index: 140;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 2px dashed var(--mdr-accent);
  background: var(--mdr-accent-soft);
  pointer-events: none;
}

.app__drop-hint {
  padding: 14px 26px;
  border-radius: 10px;
  background: var(--mdr-bg-raised);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
  color: var(--mdr-text);
  font-size: 15px;
  font-weight: 600;
}
</style>

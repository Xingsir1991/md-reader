<script setup lang="ts">
// 左侧文件树：按目录展示工作区里的文档，带文件名筛选和右键菜单（在资源管理器中显示 / 用默认程序打开 / 复制路径）
import { computed, onMounted, onUnmounted, ref } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import TreeItem from '@/components/TreeItem.vue'
import { backend, errorMessage } from '@/lib/wails'
import { useWorkspace } from '@/composables/useWorkspace'
import { toast } from '@/composables/useToast'
import type { TreeNode } from '@/types'

const { state, expanded, toggleDir, openDoc, refreshTree } = useWorkspace()

const filter = ref('')
const filterEl = ref<HTMLInputElement | null>(null)
// 右键菜单：显示位置与目标节点
const menu = ref<{ x: number; y: number; node: TreeNode } | null>(null)

// 菜单的大致尺寸，用来把菜单位置限制在窗口内
const MENU_WIDTH = 200
const MENU_ROW_HEIGHT = 32

const filtering = computed(() => Boolean(filter.value.trim()))

// 筛选时只保留文件名匹配的文档，以及它们所在的目录；目录全部展开
const visibleRoot = computed<TreeNode | null>(() => {
  const root = state.tree
  const keyword = filter.value.trim().toLowerCase()
  if (!root || !keyword) return root
  const prune = (node: TreeNode): TreeNode => {
    const children = (node.children ?? [])
      .map((child) => (child.isDir ? prune(child) : child))
      .filter((child) => child.isDir ? Boolean(child.children?.length) : child.name.toLowerCase().includes(keyword))
    return { ...node, children }
  }
  return prune(root)
})

function onContextMenu(event: MouseEvent, node: TreeNode): void {
  const rows = node.isDir ? 2 : 3
  menu.value = {
    x: Math.min(event.clientX, window.innerWidth - MENU_WIDTH - 8),
    y: Math.min(event.clientY, window.innerHeight - rows * MENU_ROW_HEIGHT - 20),
    node,
  }
}

// 在菜单以外的地方点击或右键，都把菜单关掉
function onDocumentPointerDown(event: MouseEvent): void {
  if (!(event.target as HTMLElement | null)?.closest('.mdr-menu')) menu.value = null
}

function onDocumentKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') menu.value = null
}

// 右键菜单的三个动作；failure 是动作失败时提示的开头
const MENU_ACTIONS = {
  reveal: { failure: '打开资源管理器失败', run: (node: TreeNode) => backend.revealInExplorer(node.path) },
  external: { failure: '打开失败', run: (node: TreeNode) => backend.openExternal(node.path) },
  copy: { failure: '复制失败', run: (node: TreeNode) => backend.copyText(node.path) },
}
type MenuActionName = keyof typeof MENU_ACTIONS

/** 收起菜单后执行对应动作，失败时给出提示 */
async function runMenuAction(name: MenuActionName): Promise<void> {
  const node = menu.value?.node
  menu.value = null
  if (!node) return
  const { failure, run } = MENU_ACTIONS[name]
  try {
    await run(node)
  } catch (error) {
    toast(`${failure}：${errorMessage(error)}`, 'error')
  }
}

async function onRefresh(): Promise<void> {
  try {
    await refreshTree()
  } catch (error) {
    toast(`刷新目录树失败：${errorMessage(error)}`, 'error')
  }
}

onMounted(() => {
  document.addEventListener('mousedown', onDocumentPointerDown)
  document.addEventListener('contextmenu', onDocumentPointerDown)
  document.addEventListener('keydown', onDocumentKeydown)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', onDocumentPointerDown)
  document.removeEventListener('contextmenu', onDocumentPointerDown)
  document.removeEventListener('keydown', onDocumentKeydown)
})
</script>

<template>
  <div class="file-tree">
    <div class="file-tree__filter" @click="filterEl?.focus()">
      <AppIcon name="search" :size="14" />
      <input ref="filterEl" v-model="filter" placeholder="筛选文件名" spellcheck="false" />
      <button v-if="filter" class="mdr-icon-btn file-tree__clear" type="button" title="清空" @click="filter = ''">
        <AppIcon name="x" :size="13" />
      </button>
    </div>

    <div class="file-tree__body">
      <TreeItem
        v-for="child in visibleRoot?.children ?? []"
        :key="child.path"
        :node="child"
        :depth="0"
        :active-path="state.doc?.path ?? ''"
        :expanded="expanded"
        :filtering="filtering"
        @toggle="toggleDir"
        @open="openDoc"
        @contextmenu="onContextMenu"
      />
      <p v-if="!visibleRoot?.children?.length" class="file-tree__empty">
        {{ filtering ? '没有匹配的文档' : '这个文件夹里没有 Markdown 文档' }}
      </p>
    </div>

    <div class="file-tree__footer">
      <span>{{ state.docCount }} 篇文档</span>
      <button class="mdr-icon-btn" type="button" title="刷新目录树 (F5)" @click="onRefresh">
        <AppIcon name="refresh" :size="14" />
      </button>
    </div>

    <Teleport to="body">
      <div v-if="menu" class="mdr-menu" :style="{ left: `${menu.x}px`, top: `${menu.y}px` }">
        <button class="mdr-menu__item" type="button" @click="runMenuAction('reveal')">
          在资源管理器中显示
        </button>
        <button v-if="!menu.node.isDir" class="mdr-menu__item" type="button" @click="runMenuAction('external')">
          用默认程序打开
        </button>
        <div class="mdr-menu__sep" />
        <button class="mdr-menu__item" type="button" @click="runMenuAction('copy')">
          复制路径
        </button>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.file-tree {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--mdr-bg-panel);
}

.file-tree__filter {
  display: flex;
  flex: none;
  align-items: center;
  gap: 7px;
  height: 32px;
  margin: 8px 10px 6px;
  padding: 0 8px;
  border: 1px solid var(--mdr-border);
  border-radius: 6px;
  background: var(--mdr-bg-raised);
  color: var(--mdr-text-tertiary);
  cursor: text;
}

.file-tree__filter input {
  flex: 1;
  min-width: 0;
  font-size: 12.5px;
}

.file-tree__clear {
  width: 20px;
  height: 20px;
}

.file-tree__body {
  flex: 1;
  padding: 0 6px 8px;
  overflow-y: auto;
  overscroll-behavior: contain;
}

.file-tree__empty {
  margin: 0;
  padding: 18px 10px;
  color: var(--mdr-text-tertiary);
  font-size: 12.5px;
}

.file-tree__footer {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: space-between;
  height: 34px;
  padding: 0 6px 0 12px;
  border-top: 1px solid var(--mdr-border);
  color: var(--mdr-text-tertiary);
  font-size: 12px;
}
</style>

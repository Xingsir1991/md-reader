<script setup lang="ts">
// 目录树的单个节点（递归组件）：文件夹点击展开/收起，文档点击打开
import { computed } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import type { TreeNode } from '@/types'

const props = defineProps<{
  node: TreeNode
  depth: number
  /** 正在阅读的文档路径，用来高亮对应的那一行 */
  activePath: string
  /** 展开状态的目录集合 */
  expanded: Set<string>
  /** 正在按文件名筛选：此时所有目录强制展开 */
  filtering: boolean
}>()

const emit = defineEmits<{
  toggle: [path: string]
  open: [path: string]
  contextmenu: [event: MouseEvent, node: TreeNode]
}>()

const isExpanded = computed(() => props.filtering || props.expanded.has(props.node.path))

function onRowClick(): void {
  if (props.node.isDir) emit('toggle', props.node.path)
  else emit('open', props.node.path)
}
</script>

<template>
  <div class="tree-item">
    <!-- 右键事件阻止冒泡：文档级的"点别处关闭右键菜单"监听不能再收到这次右键，否则刚打开的菜单会被立刻关掉 -->
    <div
      class="tree-item__row"
      :class="{ 'is-active': !node.isDir && node.path === activePath }"
      :style="{ paddingLeft: `${depth * 14 + 8}px` }"
      :title="node.path"
      @click="onRowClick"
      @contextmenu.stop.prevent="emit('contextmenu', $event, node)"
    >
      <AppIcon
        v-if="node.isDir"
        class="tree-item__chevron"
        :name="isExpanded ? 'chevron-down' : 'chevron-right'"
        :size="13"
      />
      <!-- 文档行没有展开箭头，用等宽的占位让图标和文件夹对齐 -->
      <span v-else class="tree-item__chevron-space" />
      <AppIcon
        class="tree-item__icon"
        :name="node.isDir ? (isExpanded ? 'folder-open' : 'folder') : 'file-text'"
        :size="15"
      />
      <span class="tree-item__label">{{ node.name }}</span>
    </div>
    <div v-if="node.isDir && isExpanded" class="tree-item__children">
      <TreeItem
        v-for="child in node.children"
        :key="child.path"
        :node="child"
        :depth="depth + 1"
        :active-path="activePath"
        :expanded="expanded"
        :filtering="filtering"
        @toggle="emit('toggle', $event)"
        @open="emit('open', $event)"
        @contextmenu="(event, node) => emit('contextmenu', event, node)"
      />
    </div>
  </div>
</template>

<style scoped>
.tree-item__row {
  display: flex;
  align-items: center;
  gap: 5px;
  height: 27px;
  padding-right: 8px;
  border-radius: 6px;
  color: var(--mdr-text-secondary);
  cursor: default;
  user-select: none;
}

.tree-item__row:hover {
  background: var(--mdr-bg-hover);
  color: var(--mdr-text);
}

.tree-item__row.is-active {
  background: var(--mdr-accent-soft);
  color: var(--mdr-accent);
  font-weight: 600;
}

.tree-item__chevron {
  color: var(--mdr-text-tertiary);
}

/* 文档行没有展开箭头，用等宽的占位让图标和文件夹对齐 */
.tree-item__chevron-space {
  flex: none;
  width: 13px;
}

.tree-item__icon {
  color: var(--mdr-text-tertiary);
}

.tree-item__row.is-active .tree-item__icon {
  color: var(--mdr-accent);
}

.tree-item__label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

<script setup lang="ts">
// 大纲面板：列出当前文档的标题，跟随滚动高亮"正在读的那一节"，点击跳转
import { computed, nextTick, watch } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import type { Heading } from '@/types'

const props = defineProps<{ headings: Heading[]; activeId: string }>()

const emit = defineEmits<{ select: [id: string]; close: [] }>()

// 标题 id → 对应的列表项元素，当前标题变化时用它把大纲滚到可见位置
const itemElements = new Map<string, HTMLElement>()

// 最顶层标题不缩进，更深层级按相对层级缩进；一篇只有 H2/H3 的文档不会白白空出一级
const minLevel = computed(() => props.headings.reduce((min, heading) => Math.min(min, heading.level), 6))

function setItemElement(id: string, element: unknown): void {
  const item = element as HTMLElement | null
  if (item) itemElements.set(id, item)
  else itemElements.delete(id)
}

watch(
  () => props.activeId,
  async (id) => {
    if (!id) return
    await nextTick()
    itemElements.get(id)?.scrollIntoView({ block: 'nearest' })
  },
)
</script>

<template>
  <div class="outline">
    <div class="panel-header">
      <span class="panel-header__title">大纲</span>
      <span class="panel-header__meta">{{ headings.length }} 个标题</span>
      <span class="panel-header__spacer" />
      <button class="mdr-icon-btn" type="button" title="隐藏面板 (Ctrl+Shift+O)" @click="emit('close')">
        <AppIcon name="x" :size="15" />
      </button>
    </div>
    <nav v-if="headings.length" class="outline__list">
      <button
        v-for="heading in headings"
        :key="heading.id"
        :ref="(element) => setItemElement(heading.id, element)"
        class="outline__item"
        :class="{ 'is-active': heading.id === activeId }"
        :style="{ paddingLeft: `${(heading.level - minLevel) * 14 + 12}px` }"
        :title="heading.text"
        type="button"
        @click="emit('select', heading.id)"
      >
        {{ heading.text }}
      </button>
    </nav>
    <p v-else class="outline__empty">这篇文档没有标题</p>
  </div>
</template>

<style scoped>
.outline {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--mdr-bg-panel);
}

.outline__list {
  flex: 1;
  padding: 8px 6px 12px;
  overflow-y: auto;
  overscroll-behavior: contain;
}

.outline__item {
  display: block;
  width: 100%;
  padding: 5px 8px;
  overflow: hidden;
  border-radius: 6px;
  color: var(--mdr-text-secondary);
  font-size: 12.5px;
  line-height: 1.5;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.outline__item:hover {
  background: var(--mdr-bg-hover);
  color: var(--mdr-text);
}

.outline__item.is-active {
  background: var(--mdr-accent-soft);
  color: var(--mdr-accent);
  font-weight: 600;
}

.outline__empty {
  margin: 0;
  padding: 18px 14px;
  color: var(--mdr-text-tertiary);
  font-size: 12.5px;
}
</style>

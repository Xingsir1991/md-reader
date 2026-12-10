<script setup lang="ts">
// 快速打开：按文件名模糊匹配工作区里的文档，键盘上下选择、回车打开
import { computed, nextTick, ref, watch } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import { fuzzyMatch, toSegments } from '@/lib/fuzzy'
import type { FlatDoc, TextSegment } from '@/types'

const props = defineProps<{ docs: FlatDoc[] }>()

const open = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{ select: [path: string] }>()

// 列表最多显示这么多条，再多既看不完也拖慢渲染
const MAX_RESULTS = 60

const query = ref('')
const activeIndex = ref(0)
const inputEl = ref<HTMLInputElement | null>(null)
const listEl = ref<HTMLElement | null>(null)

interface Candidate {
  path: string
  dir: string
  /** 文件名切成的片段，命中的字符高亮 */
  nameSegments: TextSegment[]
}

const candidates = computed<Candidate[]>(() => {
  const keyword = query.value.trim()
  const matched: { doc: FlatDoc; score: number; marks: boolean[] }[] = []
  for (const doc of props.docs) {
    const name = fuzzyMatch(keyword, doc.name)
    if (!name) continue
    // 路径里也命中只是次要加分，排序仍然以文件名的匹配质量为主
    const dir = fuzzyMatch(keyword, doc.dir)
    matched.push({ doc, score: name.score + (dir?.score ?? 0) * 0.3, marks: name.marks })
  }
  // 关键词为空时保持目录树的顺序
  if (keyword) matched.sort((a, b) => b.score - a.score)
  return matched.slice(0, MAX_RESULTS).map(({ doc, marks }) => ({
    path: doc.path,
    dir: doc.dir,
    nameSegments: toSegments(doc.name, marks),
  }))
})

// 每次打开都从空白关键词开始，并把焦点放进输入框
watch(open, async (isOpen) => {
  if (!isOpen) return
  query.value = ''
  await nextTick()
  inputEl.value?.focus()
})

// 结果变了就回到第一项
watch(candidates, () => {
  activeIndex.value = 0
})

// 选中项变化（键盘或鼠标）或结果列表变化后，保证选中项在列表里可见
watch([candidates, activeIndex], async () => {
  await nextTick()
  listEl.value?.querySelector('.is-active')?.scrollIntoView({ block: 'nearest' })
})

/** 选定一项：收起面板并通知上层打开 */
function choose(item: Candidate): void {
  open.value = false
  emit('select', item.path)
}

function confirmActive(): void {
  const item = candidates.value[activeIndex.value]
  if (item) choose(item)
}

function onKeydown(event: KeyboardEvent) {
  const total = candidates.value.length
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    if (!total) return
    const step = event.key === 'ArrowDown' ? 1 : -1
    activeIndex.value = (activeIndex.value + step + total) % total
  } else if (event.key === 'Enter') {
    event.preventDefault()
    confirmActive()
  } else if (event.key === 'Escape') {
    event.stopPropagation()
    open.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="quick-open" @click.self="open = false">
      <div class="quick-open__dialog" role="dialog" aria-label="快速打开">
        <div class="quick-open__input-row">
          <AppIcon name="search" :size="16" />
          <input
            ref="inputEl"
            v-model="query"
            placeholder="输入文件名，回车打开"
            spellcheck="false"
            @keydown="onKeydown"
          />
        </div>
        <div ref="listEl" class="quick-open__list">
          <button
            v-for="(item, index) in candidates"
            :key="item.path"
            class="quick-open__item"
            :class="{ 'is-active': index === activeIndex }"
            type="button"
            @click="choose(item)"
            @mousemove="activeIndex = index"
          >
            <AppIcon name="file-text" :size="15" />
            <span class="quick-open__name">
              <template v-for="segment in item.nameSegments" :key="segment.start">
                <b v-if="segment.hit">{{ segment.text }}</b>
                <template v-else>{{ segment.text }}</template>
              </template>
            </span>
            <span class="quick-open__dir">{{ item.dir }}</span>
          </button>
          <p v-if="!candidates.length" class="quick-open__empty">没有匹配的文档</p>
        </div>
        <div class="quick-open__hint">
          <kbd>↑</kbd><kbd>↓</kbd> 选择&nbsp;&nbsp;<kbd>Enter</kbd> 打开&nbsp;&nbsp;<kbd>Esc</kbd> 关闭
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.quick-open {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 12vh;
  background: var(--mdr-overlay);
}

.quick-open__dialog {
  display: flex;
  flex-direction: column;
  width: 580px;
  max-width: calc(100vw - 48px);
  overflow: hidden;
  border: 1px solid var(--mdr-border);
  border-radius: 10px;
  background: var(--mdr-bg-raised);
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.3);
}

.quick-open__input-row {
  display: flex;
  flex: none;
  align-items: center;
  gap: 10px;
  height: 50px;
  padding: 0 16px;
  border-bottom: 1px solid var(--mdr-border);
  color: var(--mdr-text-tertiary);
}

.quick-open__input-row input {
  flex: 1;
  min-width: 0;
  font-size: 15px;
}

.quick-open__list {
  max-height: 52vh;
  overflow-y: auto;
  padding: 6px;
}

.quick-open__item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 36px;
  padding: 4px 10px;
  border-radius: 6px;
  color: var(--mdr-text-secondary);
  text-align: left;
}

.quick-open__item.is-active {
  background: var(--mdr-accent-soft);
  color: var(--mdr-text);
}

.quick-open__name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: var(--mdr-text);
  font-size: 13.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.quick-open__name b {
  color: var(--mdr-accent);
  font-weight: 700;
}

.quick-open__dir {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.quick-open__empty {
  margin: 0;
  padding: 26px 12px;
  color: var(--mdr-text-tertiary);
  text-align: center;
}

.quick-open__hint {
  flex: none;
  padding: 8px 14px;
  border-top: 1px solid var(--mdr-border);
  color: var(--mdr-text-tertiary);
  font-size: 12px;
}
</style>

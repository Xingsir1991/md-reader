<script setup lang="ts">
// 全文搜索面板：调用后端在当前工作区的所有文档里找关键词，按文件分组列出命中行；点击命中行跳到对应位置
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import { backend, errorMessage } from '@/lib/wails'
import { markAll } from '@/lib/fuzzy'
import type { SearchFileResult, TextSegment } from '@/types'

const props = defineProps<{
  /** 面板当前是否显示；显示时把焦点放进输入框 */
  visible: boolean
}>()

const emit = defineEmits<{ select: [path: string, line: number]; close: [] }>()

// 输入停顿这么久之后再发起搜索，避免每敲一个字都读一遍磁盘
const SEARCH_DEBOUNCE_MS = 200

const query = ref('')
const results = ref<SearchFileResult[]>([])
const searching = ref(false)
const truncated = ref(false)
const timeMs = ref(0)
const error = ref('')
const inputEl = ref<HTMLInputElement | null>(null)

let debounce = 0
let searchSequence = 0

interface MatchRow {
  key: string
  line: number
  segments: TextSegment[]
}

interface FileGroup {
  path: string
  name: string
  total: number
  rows: MatchRow[]
}

const groups = computed<FileGroup[]>(() => {
  const keyword = query.value.trim()
  return results.value.map((file) => ({
    path: file.path,
    name: file.name,
    total: file.total,
    rows: file.matches.map((match) => ({
      key: `${file.path}:${match.line}`,
      line: match.line,
      segments: markAll(match.text, keyword),
    })),
  }))
})

const matchCount = computed(() => results.value.reduce((sum, file) => sum + file.total, 0))

watch(
  () => props.visible,
  async (visible) => {
    if (!visible) return
    await nextTick()
    inputEl.value?.focus()
    inputEl.value?.select()
  },
)

watch(query, () => {
  clearTimeout(debounce)
  error.value = ''
  if (!query.value.trim()) {
    // 清空关键词：作废进行中的搜索并直接清空结果
    searchSequence++
    results.value = []
    truncated.value = false
    searching.value = false
    return
  }
  searching.value = true
  debounce = window.setTimeout(runSearch, SEARCH_DEBOUNCE_MS)
})

async function runSearch(): Promise<void> {
  const sequence = ++searchSequence
  try {
    const found = await backend.search(query.value.trim())
    // 关键词已经变了，丢弃这次过期的结果
    if (sequence !== searchSequence) return
    results.value = found.files
    truncated.value = found.truncated
    timeMs.value = found.timeMs
  } catch (failure) {
    if (sequence === searchSequence) error.value = errorMessage(failure)
  } finally {
    if (sequence === searchSequence) searching.value = false
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.stopPropagation()
    emit('close')
  } else if (event.key === 'Enter') {
    const first = groups.value[0]
    if (first) emit('select', first.path, first.rows[0]?.line ?? 0)
  }
}

/** 把焦点放进搜索框并选中已有文字：面板显示出来时，以及快捷键再次按下时（由上层调用） */
function focusInput(): void {
  inputEl.value?.focus()
  inputEl.value?.select()
}

onMounted(focusInput)

onUnmounted(() => {
  clearTimeout(debounce)
  // 让尚未返回的搜索结果作废，避免卸载后还往状态里写
  searchSequence++
})

defineExpose({ focusInput })
</script>

<template>
  <div class="search-panel">
    <div class="panel-header">
      <span class="panel-header__title">全文搜索</span>
      <button class="mdr-icon-btn" type="button" title="隐藏面板 (Esc)" @click="emit('close')">
        <AppIcon name="x" :size="15" />
      </button>
    </div>
    <div class="search-panel__input-row">
      <AppIcon name="text-search" :size="15" />
      <input
        ref="inputEl"
        v-model="query"
        placeholder="在所有文档中搜索"
        spellcheck="false"
        @keydown="onKeydown"
      />
    </div>

    <div class="search-panel__summary">
      <template v-if="query.trim()">
        <span v-if="searching">搜索中…</span>
        <span v-else-if="error" class="search-panel__error">{{ error }}</span>
        <span v-else>{{ matchCount }} 处命中 · {{ results.length }} 个文档 · {{ timeMs }} ms</span>
      </template>
      <span v-else>不区分大小写</span>
    </div>

    <div class="search-panel__results">
      <section v-for="group in groups" :key="group.path" class="search-panel__group">
        <button
          class="search-panel__file"
          type="button"
          :title="group.path"
          @click="emit('select', group.path, group.rows[0]?.line ?? 0)"
        >
          <AppIcon name="file-text" :size="14" />
          <span class="search-panel__file-name">{{ group.name }}</span>
          <span class="search-panel__file-count">{{ group.total }}</span>
        </button>
        <button
          v-for="row in group.rows"
          :key="row.key"
          class="search-panel__row"
          type="button"
          @click="emit('select', group.path, row.line)"
        >
          <span class="search-panel__line">{{ row.line }}</span>
          <span class="search-panel__text">
            <template v-for="segment in row.segments" :key="segment.start">
              <mark v-if="segment.hit">{{ segment.text }}</mark>
              <template v-else>{{ segment.text }}</template>
            </template>
          </span>
        </button>
      </section>
      <p v-if="query.trim() && !searching && !error && !groups.length" class="search-panel__empty">
        没有找到包含"{{ query.trim() }}"的内容
      </p>
      <p v-if="truncated" class="search-panel__truncated">结果较多，只显示前面一部分</p>
    </div>
  </div>
</template>

<style scoped>
.search-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--mdr-bg-panel);
}

.search-panel__input-row {
  display: flex;
  flex: none;
  align-items: center;
  gap: 8px;
  height: 34px;
  margin: 10px 10px 4px;
  padding: 0 10px;
  border: 1px solid var(--mdr-border);
  border-radius: 6px;
  background: var(--mdr-bg-raised);
  color: var(--mdr-text-tertiary);
}

.search-panel__input-row input {
  flex: 1;
  min-width: 0;
}

.search-panel__summary {
  flex: none;
  padding: 0 12px 6px;
  color: var(--mdr-text-tertiary);
  font-size: 12px;
}

.search-panel__error {
  color: var(--mdr-accent);
}

.search-panel__results {
  flex: 1;
  padding: 0 6px 12px;
  overflow-y: auto;
  overscroll-behavior: contain;
}

.search-panel__group {
  margin-bottom: 6px;
}

.search-panel__file {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  height: 28px;
  padding: 0 8px;
  border-radius: 6px;
  color: var(--mdr-text);
  font-weight: 600;
  text-align: left;
}

.search-panel__file:hover {
  background: var(--mdr-bg-hover);
}

.search-panel__file-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.search-panel__file-count {
  flex: none;
  min-width: 18px;
  padding: 0 6px;
  border-radius: 9px;
  background: var(--mdr-bg-active);
  color: var(--mdr-text-secondary);
  font-size: 11px;
  font-weight: 400;
  line-height: 18px;
  text-align: center;
}

.search-panel__row {
  display: flex;
  gap: 8px;
  width: 100%;
  padding: 4px 8px 4px 22px;
  border-radius: 6px;
  text-align: left;
}

.search-panel__row:hover {
  background: var(--mdr-bg-hover);
}

.search-panel__line {
  flex: none;
  width: 30px;
  color: var(--mdr-text-tertiary);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  line-height: 1.7;
  text-align: right;
}

.search-panel__text {
  flex: 1;
  min-width: 0;
  color: var(--mdr-text-secondary);
  font-size: 12px;
  line-height: 1.7;
  /* 最多显示两行，超出部分省略 */
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
}

.search-panel__text mark {
  padding: 0 1px;
  border-radius: 2px;
  background: var(--mdr-mark);
  color: inherit;
  font-weight: 600;
}

.search-panel__empty,
.search-panel__truncated {
  margin: 0;
  padding: 14px 8px;
  color: var(--mdr-text-tertiary);
  font-size: 12px;
}
</style>

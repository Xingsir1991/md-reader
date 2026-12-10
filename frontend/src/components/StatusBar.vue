<script setup lang="ts">
// 底部状态栏：显示当前文档的字数、预计阅读时间、修改时间
import { computed } from 'vue'

import { countWords, estimateMinutes, formatDateTime } from '@/lib/text'
import type { DocContent } from '@/types'

const props = defineProps<{ doc: DocContent | null; loading: boolean }>()

const words = computed(() => (props.doc ? countWords(props.doc.content) : 0))
const minutes = computed(() => estimateMinutes(words.value))
const lineCount = computed(() => (props.doc ? props.doc.content.split('\n').length : 0))
const modifiedAt = computed(() => (props.doc ? formatDateTime(props.doc.modTime) : ''))
</script>

<template>
  <footer class="status-bar">
    <template v-if="doc">
      <span>{{ words }} 字</span>
      <span v-if="minutes">约 {{ minutes }} 分钟读完</span>
      <span>{{ lineCount }} 行</span>
      <span>修改于 {{ modifiedAt }}</span>
      <span class="status-bar__path" :title="doc.path">{{ doc.path }}</span>
    </template>
    <span v-else>{{ loading ? '读取中…' : '就绪' }}</span>
    <span class="status-bar__hint">
      <kbd>Ctrl</kbd>+<kbd>K</kbd> 快速打开&nbsp;&nbsp;<kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>F</kbd> 全文搜索
    </span>
  </footer>
</template>

<style scoped>
.status-bar {
  display: flex;
  flex: none;
  align-items: center;
  gap: 14px;
  height: 26px;
  padding: 0 12px;
  border-top: 1px solid var(--mdr-border);
  background: var(--mdr-bg-panel);
  color: var(--mdr-text-tertiary);
  font-size: 12px;
  white-space: nowrap;
}

.status-bar__path {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
}

.status-bar__hint {
  flex: none;
}

.status-bar__hint kbd {
  padding: 0 4px;
  font-size: 10px;
}
</style>

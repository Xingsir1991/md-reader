<script setup lang="ts">
// 页内查找条：只负责输入和"上一条 / 下一条"按钮；命中的计算与滚动定位由 DocView 完成
import { computed, nextTick, ref, watch } from 'vue'

import AppIcon from '@/components/AppIcon.vue'

const props = defineProps<{
  /** 命中总数 */
  count: number
  /** 当前所在的命中序号，从 1 开始；没有命中时为 0 */
  current: number
}>()

const open = defineModel<boolean>('open', { required: true })
const query = defineModel<string>('query', { required: true })

const emit = defineEmits<{ next: []; prev: [] }>()

const inputEl = ref<HTMLInputElement | null>(null)

const summary = computed(() => {
  if (props.count) return `${props.current} / ${props.count}`
  return query.value ? '无结果' : ''
})

// 每次打开都把焦点放回输入框并全选，方便直接改关键词
watch(open, async (isOpen) => {
  if (!isOpen) return
  await nextTick()
  inputEl.value?.focus()
  inputEl.value?.select()
})

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter') {
    event.preventDefault()
    if (event.shiftKey) emit('prev')
    else emit('next')
  } else if (event.key === 'Escape') {
    // 阻止冒泡：Esc 只关掉查找条，不要同时触发应用层的其它关闭动作
    event.preventDefault()
    event.stopPropagation()
    open.value = false
  }
}
</script>

<template>
  <div v-show="open" class="find-bar">
    <AppIcon class="find-bar__icon" name="search" :size="14" />
    <input
      ref="inputEl"
      v-model="query"
      class="find-bar__input"
      placeholder="在当前文档中查找"
      spellcheck="false"
      @keydown="onKeydown"
    />
    <span class="find-bar__count">{{ summary }}</span>
    <button
      class="mdr-icon-btn find-bar__btn"
      type="button"
      title="上一个 (Shift+Enter)"
      :disabled="!count"
      @click="emit('prev')"
    >
      <AppIcon name="chevron-up" :size="15" />
    </button>
    <button
      class="mdr-icon-btn find-bar__btn"
      type="button"
      title="下一个 (Enter)"
      :disabled="!count"
      @click="emit('next')"
    >
      <AppIcon name="chevron-down" :size="15" />
    </button>
    <button class="mdr-icon-btn find-bar__btn" type="button" title="关闭 (Esc)" @click="open = false">
      <AppIcon name="x" :size="15" />
    </button>
  </div>
</template>

<style scoped>
.find-bar {
  position: absolute;
  top: 12px;
  right: 28px;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 4px;
  height: 38px;
  padding: 0 6px 0 12px;
  border: 1px solid var(--mdr-border);
  border-radius: 8px;
  background: var(--mdr-bg-raised);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.14);
}

.find-bar__icon {
  color: var(--mdr-text-tertiary);
}

.find-bar__input {
  width: 190px;
  font-size: 13px;
}

.find-bar__count {
  min-width: 48px;
  color: var(--mdr-text-tertiary);
  font-size: 12px;
  text-align: center;
}

.find-bar__btn {
  width: 26px;
  height: 26px;
}
</style>

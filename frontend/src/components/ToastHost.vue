<script setup lang="ts">
// 提示消息的展示位：固定在窗口底部中间，多条依次排列，到时间自动消失
import { toasts } from '@/composables/useToast'
</script>

<template>
  <div class="toast-host">
    <TransitionGroup name="toast">
      <div
        v-for="item in toasts"
        :key="item.id"
        class="toast-host__item"
        :class="`is-${item.kind}`"
        role="status"
      >
        {{ item.text }}
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast-host {
  position: fixed;
  bottom: 42px;
  left: 50%;
  z-index: 150;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  pointer-events: none;
  transform: translateX(-50%);
}

.toast-host__item {
  max-width: 70vw;
  padding: 9px 16px;
  overflow: hidden;
  border-radius: 8px;
  background: var(--mdr-bg-raised);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.2);
  color: var(--mdr-text);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.toast-host__item.is-error {
  border-left: 3px solid var(--mdr-accent);
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
</style>

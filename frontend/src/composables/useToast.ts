// 轻量提示：界面角落短暂显示一条消息，用于把后端操作的失败原因告诉用户

import { reactive } from 'vue'

export interface ToastItem {
  id: number
  text: string
  kind: 'info' | 'error'
}

const DEFAULT_DURATION_MS = 2800
// 错误停留久一些，给用户看清原因的时间
const ERROR_DURATION_MS = 5200

const toasts = reactive<ToastItem[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let sequence = 0

function dismissToast(id: number): void {
  const index = toasts.findIndex((item) => item.id === id)
  if (index !== -1) toasts.splice(index, 1)
  const timer = timers.get(id)
  if (timer) {
    clearTimeout(timer)
    timers.delete(id)
  }
}

function toast(text: string, kind: ToastItem['kind'] = 'info'): void {
  const id = ++sequence
  toasts.push({ id, text, kind })
  if (toasts.length > 3) dismissToast(toasts[0].id)
  timers.set(
    id,
    setTimeout(() => dismissToast(id), kind === 'error' ? ERROR_DURATION_MS : DEFAULT_DURATION_MS),
  )
}

export { dismissToast, toast, toasts }

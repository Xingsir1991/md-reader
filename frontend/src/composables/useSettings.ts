// 阅读设置：明暗主题、字号、字体、版心宽度、侧栏宽度与显隐。
// 整个应用只有这一份设置，改动后立即写到 <html> 的变量上，并持久化到 localStorage。

import { computed, reactive, ref, watch, type WatchStopHandle } from 'vue'

export type ThemeMode = 'system' | 'light' | 'dark'
export type ReadingWidth = 'narrow' | 'standard' | 'wide'
export type RightPanel = 'outline' | 'search' | 'hidden'

export interface Settings {
  /** 主题：跟随系统 / 固定浅色 / 固定深色 */
  theme: ThemeMode
  /** 正文字号（像素） */
  fontSize: number
  /** 是否用宋体（衬线字体）显示正文 */
  serif: boolean
  /** 版心宽度 */
  width: ReadingWidth
  sidebarVisible: boolean
  sidebarWidth: number
  /** 右侧面板当前显示的内容 */
  rightPanel: RightPanel
  rightWidth: number
}

// index.html 里那段首帧脚本直接读这个键名和默认字号，改这里时要同步改那边
const STORAGE_KEY = 'md-reader:settings'
const DEFAULTS: Settings = {
  theme: 'system',
  fontSize: 17,
  serif: false,
  width: 'standard',
  sidebarVisible: true,
  sidebarWidth: 260,
  rightPanel: 'outline',
  rightWidth: 280,
}

export const FONT_SIZE_MIN = 14
export const FONT_SIZE_MAX = 26
export const FONT_SIZE_DEFAULT = DEFAULTS.fontSize
const SIDEBAR_WIDTH_MIN = 180
const SIDEBAR_WIDTH_MAX = 480
const RIGHT_WIDTH_MIN = 200
const RIGHT_WIDTH_MAX = 560
const READING_WIDTHS: Record<ReadingWidth, number> = { narrow: 680, standard: 820, wide: 1040 }

function load(): Settings {
  try {
    const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}') as Partial<Settings>
    // 逐个字段挑拣而不是整体展开：localStorage 里混进来的未知字段不会流进设置里
    const settings = { ...DEFAULTS }
    for (const key of Object.keys(DEFAULTS) as (keyof Settings)[]) {
      const value = saved[key]
      if (typeof value === typeof DEFAULTS[key]) Object.assign(settings, { [key]: value })
    }
    return settings
  } catch {
    return { ...DEFAULTS }
  }
}

const settings = reactive<Settings>(load())
const systemDark = ref(window.matchMedia('(prefers-color-scheme: dark)').matches)
const isDark = computed(() =>
  settings.theme === 'dark' || (settings.theme === 'system' && systemDark.value)
)

function applyToDocument(): void {
  const root = document.documentElement
  root.dataset.theme = isDark.value ? 'dark' : 'light'
  root.classList.toggle('is-serif', settings.serif)
  root.style.setProperty('--mdr-font-size', `${settings.fontSize}px`)
  root.style.setProperty('--mdr-reading-width', `${READING_WIDTHS[settings.width]}px`)
}

function persist(): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings))
  } catch {
    // 存不下（比如隐私模式下）不影响本次使用，只是下次启动回到默认值
  }
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max)
}

let stopWatch: WatchStopHandle | null = null
let media: MediaQueryList | null = null
const onSystemThemeChange = (): void => {
  systemDark.value = Boolean(media?.matches)
}

/** 应用启动时调用一次：把设置写到页面上，并开始监听变化。重复调用不会叠加监听 */
function initSettings(): void {
  if (stopWatch) return
  applyToDocument()
  stopWatch = watch(settings, () => {
    applyToDocument()
    persist()
  }, { deep: true, flush: 'sync' })
  media = window.matchMedia('(prefers-color-scheme: dark)')
  media.addEventListener('change', onSystemThemeChange)
}

/** 应用卸载时调用：移除监听，避免卸载后回调还在改状态 */
function disposeSettings(): void {
  stopWatch?.()
  stopWatch = null
  media?.removeEventListener('change', onSystemThemeChange)
  media = null
}

function toggleTheme(): void {
  settings.theme = isDark.value ? 'light' : 'dark'
}

/** 调整正文字号，delta 为每次增减的像素数 */
function zoomFont(delta: number): void {
  settings.fontSize = clamp(Math.round(settings.fontSize + delta), FONT_SIZE_MIN, FONT_SIZE_MAX)
}

function resetFont(): void {
  settings.fontSize = FONT_SIZE_DEFAULT
}

function setSidebarWidth(width: number): void {
  settings.sidebarWidth = clamp(Math.round(width), SIDEBAR_WIDTH_MIN, SIDEBAR_WIDTH_MAX)
}

function setRightWidth(width: number): void {
  settings.rightWidth = clamp(Math.round(width), RIGHT_WIDTH_MIN, RIGHT_WIDTH_MAX)
}

/** 切换右侧面板：点的是当前显示的面板就收起，否则切换过去 */
function setRightPanel(panel: Exclude<RightPanel, 'hidden'>): void {
  settings.rightPanel = settings.rightPanel === panel ? 'hidden' : panel
}

export function useSettings() {
  return {
    settings,
    isDark,
    initSettings,
    disposeSettings,
    toggleTheme,
    zoomFont,
    resetFont,
    setSidebarWidth,
    setRightWidth,
    setRightPanel,
  }
}

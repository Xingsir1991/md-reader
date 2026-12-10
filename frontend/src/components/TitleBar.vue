<script setup lang="ts">
// 顶部工具栏：历史前进后退、工作区切换（含最近列表）、各功能的入口按钮，以及"阅读设置"下拉菜单
import { computed, onMounted, onUnmounted, ref } from 'vue'

import AppIcon from '@/components/AppIcon.vue'
import { folderName } from '@/lib/docPath'
import type { ReadingWidth, RightPanel, ThemeMode } from '@/composables/useSettings'
import type { RecentItem } from '@/types'

const props = defineProps<{
  root: string
  recent: RecentItem[]
  canGoBack: boolean
  canGoForward: boolean
  theme: ThemeMode
  isDark: boolean
  fontSize: number
  serif: boolean
  width: ReadingWidth
  sidebarVisible: boolean
  rightPanel: RightPanel
}>()

const emit = defineEmits<{
  back: []
  forward: []
  'toggle-sidebar': []
  'pick-workspace': []
  'open-recent': [path: string]
  'reveal-workspace': []
  find: []
  'toggle-search': []
  'quick-open': []
  'toggle-outline': []
  'toggle-fullscreen': []
  zoom: [delta: number]
  'reset-font': []
  'update:theme': [theme: ThemeMode]
  'update:serif': [serif: boolean]
  'update:width': [width: ReadingWidth]
}>()

// 设置菜单的宽度：靠右对齐时用来防止它伸出窗口右边缘
const SETTINGS_MENU_WIDTH = 268

type MenuName = 'workspace' | 'settings'

const THEMES: { value: ThemeMode; label: string }[] = [
  { value: 'system', label: '跟随系统' },
  { value: 'light', label: '浅色' },
  { value: 'dark', label: '深色' },
]
const WIDTHS: { value: ReadingWidth; label: string }[] = [
  { value: 'narrow', label: '窄' },
  { value: 'standard', label: '标准' },
  { value: 'wide', label: '宽' },
]

const menu = ref<MenuName | null>(null)
const workspaceAnchor = ref<HTMLElement | null>(null)
const settingsAnchor = ref<HTMLElement | null>(null)

// 菜单通过 Teleport 挂在 body 上，位置按触发按钮的实时位置算
const menuStyle = computed(() => {
  const anchor = (menu.value === 'workspace' ? workspaceAnchor.value : settingsAnchor.value)?.getBoundingClientRect()
  if (!anchor) return {}
  const left = menu.value === 'settings' ? Math.max(8, anchor.right - SETTINGS_MENU_WIDTH) : anchor.left
  return { left: `${left}px`, top: `${anchor.bottom + 6}px` }
})

const isSameFolder = (path: string): boolean => path.replace(/\\/g, '/').toLowerCase() === props.root.replace(/\\/g, '/').toLowerCase()

function toggleMenu(name: MenuName): void {
  menu.value = menu.value === name ? null : name
}

function chooseRecent(path: string): void {
  menu.value = null
  emit('open-recent', path)
}

function pickWorkspace(): void {
  menu.value = null
  emit('pick-workspace')
}

function revealWorkspace(): void {
  menu.value = null
  emit('reveal-workspace')
}

function toggleFullscreen(): void {
  menu.value = null
  emit('toggle-fullscreen')
}

// 点击菜单和触发按钮以外的位置时收起菜单
function onDocumentMousedown(event: MouseEvent): void {
  const target = event.target as HTMLElement | null
  if (target?.closest('.mdr-menu') || target?.closest('.title-bar__menu-anchor')) return
  menu.value = null
}

onMounted(() => document.addEventListener('mousedown', onDocumentMousedown))

onUnmounted(() => document.removeEventListener('mousedown', onDocumentMousedown))
</script>

<template>
  <header class="title-bar">
    <div class="title-bar__group">
      <button class="mdr-icon-btn" type="button" title="后退 (Alt+←)" :disabled="!canGoBack" @click="emit('back')">
        <AppIcon name="arrow-left" />
      </button>
      <button class="mdr-icon-btn" type="button" title="前进 (Alt+→)" :disabled="!canGoForward" @click="emit('forward')">
        <AppIcon name="arrow-right" />
      </button>
      <button
        class="mdr-icon-btn"
        :class="{ 'is-on': sidebarVisible }"
        type="button"
        title="显示 / 隐藏文件树 (Ctrl+B)"
        @click="emit('toggle-sidebar')"
      >
        <AppIcon name="panel-left" />
      </button>
      <div ref="workspaceAnchor" class="title-bar__menu-anchor">
        <button class="title-bar__workspace" type="button" title="切换文件夹" @click="toggleMenu('workspace')">
          <AppIcon name="folder" :size="15" />
          <span class="title-bar__root">{{ folderName(root) }}</span>
          <AppIcon name="chevron-down" :size="13" />
        </button>
      </div>
    </div>

    <div class="title-bar__group">
      <button class="mdr-icon-btn" type="button" title="在当前文档中查找 (Ctrl+F)" @click="emit('find')">
        <AppIcon name="search" />
      </button>
      <button
        class="mdr-icon-btn"
        :class="{ 'is-on': rightPanel === 'search' }"
        type="button"
        title="全文搜索 (Ctrl+Shift+F)"
        @click="emit('toggle-search')"
      >
        <AppIcon name="text-search" />
      </button>
      <button class="mdr-icon-btn" type="button" title="快速打开 (Ctrl+K)" @click="emit('quick-open')">
        <AppIcon name="zap" />
      </button>
      <button
        class="mdr-icon-btn"
        :class="{ 'is-on': rightPanel === 'outline' }"
        type="button"
        title="大纲 (Ctrl+Shift+O)"
        @click="emit('toggle-outline')"
      >
        <AppIcon name="list" />
      </button>
      <button
        class="mdr-icon-btn"
        type="button"
        :title="isDark ? '切换到浅色主题' : '切换到深色主题'"
        @click="emit('update:theme', isDark ? 'light' : 'dark')"
      >
        <AppIcon :name="isDark ? 'moon' : 'sun'" />
      </button>
      <button class="mdr-icon-btn" type="button" title="减小字号 (Ctrl+-)" @click="emit('zoom', -1)">
        <AppIcon name="minus" />
      </button>
      <button class="title-bar__font-size" type="button" title="恢复默认字号 (Ctrl+0)" @click="emit('reset-font')">
        {{ fontSize }}
      </button>
      <button class="mdr-icon-btn" type="button" title="增大字号 (Ctrl+=)" @click="emit('zoom', 1)">
        <AppIcon name="plus" />
      </button>
      <div ref="settingsAnchor" class="title-bar__menu-anchor">
        <button
          class="mdr-icon-btn"
          :class="{ 'is-on': menu === 'settings' }"
          type="button"
          title="阅读设置"
          @click="toggleMenu('settings')"
        >
          <AppIcon name="sliders" />
        </button>
      </div>
    </div>

    <Teleport to="body">
      <!-- 工作区菜单：最近打开过的文件夹 -->
      <div v-if="menu === 'workspace'" class="mdr-menu title-bar__menu" :style="menuStyle">
        <div class="mdr-menu__label">最近打开</div>
        <button
          v-for="item in recent"
          :key="item.path"
          class="mdr-menu__item"
          :class="{ 'is-selected': isSameFolder(item.path) }"
          type="button"
          :title="item.path"
          @click="chooseRecent(item.path)"
        >
          <AppIcon name="folder" :size="14" />
          <span class="title-bar__recent-name">{{ folderName(item.path) }}</span>
          <span class="title-bar__recent-path">{{ item.path }}</span>
        </button>
        <div class="mdr-menu__sep" />
        <button class="mdr-menu__item" type="button" @click="pickWorkspace">
          <AppIcon name="folder-plus" :size="14" />
          打开文件夹…
          <span class="mdr-menu__shortcut">Ctrl+O</span>
        </button>
        <button class="mdr-menu__item" type="button" @click="revealWorkspace">
          <AppIcon name="external-link" :size="14" />
          在资源管理器中查看
        </button>
      </div>

      <!-- 阅读设置菜单 -->
      <div v-if="menu === 'settings'" class="mdr-menu title-bar__menu title-bar__menu--settings" :style="menuStyle">
        <div class="mdr-menu__label">主题</div>
        <div class="title-bar__segmented">
          <button
            v-for="option in THEMES"
            :key="option.value"
            class="title-bar__segment"
            :class="{ 'is-on': theme === option.value }"
            type="button"
            @click="emit('update:theme', option.value)"
          >
            {{ option.label }}
          </button>
        </div>
        <div class="mdr-menu__label">字体</div>
        <div class="title-bar__segmented">
          <button class="title-bar__segment" :class="{ 'is-on': !serif }" type="button" @click="emit('update:serif', false)">
            黑体
          </button>
          <button class="title-bar__segment" :class="{ 'is-on': serif }" type="button" @click="emit('update:serif', true)">
            宋体
          </button>
        </div>
        <div class="mdr-menu__label">版心宽度</div>
        <div class="title-bar__segmented">
          <button
            v-for="option in WIDTHS"
            :key="option.value"
            class="title-bar__segment"
            :class="{ 'is-on': width === option.value }"
            type="button"
            @click="emit('update:width', option.value)"
          >
            {{ option.label }}
          </button>
        </div>
        <div class="mdr-menu__sep" />
        <button class="mdr-menu__item" type="button" @click="toggleFullscreen">
          <AppIcon name="maximize" :size="14" />
          切换全屏
          <span class="mdr-menu__shortcut">F11</span>
        </button>
      </div>
    </Teleport>
  </header>
</template>

<style scoped>
.title-bar {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: space-between;
  height: 44px;
  padding: 0 6px 0 4px;
  border-bottom: 1px solid var(--mdr-border);
  background: var(--mdr-bg-panel);
}

.title-bar__group {
  display: flex;
  align-items: center;
  gap: 2px;
  min-width: 0;
}

.title-bar__menu-anchor {
  display: flex;
}

.title-bar__workspace {
  display: flex;
  align-items: center;
  gap: 7px;
  max-width: 320px;
  height: 30px;
  padding: 0 10px;
  border-radius: 6px;
  color: var(--mdr-text);
}

.title-bar__workspace:hover {
  background: var(--mdr-bg-hover);
}

.title-bar__root {
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.title-bar__font-size {
  min-width: 34px;
  height: 30px;
  padding: 0 6px;
  border-radius: 6px;
  color: var(--mdr-text-secondary);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.title-bar__font-size:hover {
  background: var(--mdr-bg-hover);
  color: var(--mdr-text);
}

/* 菜单通过 Teleport 挂到 body 上，这里仍然用 scoped：传送出去的元素带着本组件的 scope 标记 */
.title-bar__menu {
  width: 340px;
}

.title-bar__menu--settings {
  width: 268px;
}

.title-bar__recent-name {
  flex: none;
  max-width: 45%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.title-bar__recent-path {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: var(--mdr-text-tertiary);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.title-bar__segmented {
  display: flex;
  gap: 2px;
  margin: 2px 6px 4px;
  padding: 2px;
  border-radius: 6px;
  background: var(--mdr-bg-panel);
}

.title-bar__segment {
  flex: 1;
  height: 26px;
  border-radius: 4px;
  color: var(--mdr-text-secondary);
  font-size: 12.5px;
}

.title-bar__segment:hover {
  color: var(--mdr-text);
}

.title-bar__segment.is-on {
  background: var(--mdr-bg-raised);
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.12);
  color: var(--mdr-text);
  font-weight: 600;
}
</style>

<script setup lang="ts">
// 欢迎页：还没打开文件夹时显示，引导用户打开文件夹，或回到最近打开过的文件夹
import AppIcon from '@/components/AppIcon.vue'
import { folderName } from '@/lib/docPath'
import type { RecentItem } from '@/types'

defineProps<{ recent: RecentItem[] }>()

const emit = defineEmits<{ pick: []; 'open-recent': [path: string] }>()
</script>

<template>
  <div class="welcome">
    <div class="welcome__card">
      <AppIcon class="welcome__icon" name="book-open" :size="46" />
      <h1 class="welcome__title">MD 阅读器</h1>
      <p class="welcome__lead">打开一个存放 Markdown 文档的文件夹，开始阅读</p>
      <button class="welcome__primary" type="button" @click="emit('pick')">
        <AppIcon name="folder-plus" :size="17" />
        打开文件夹
      </button>
      <p class="welcome__tip">也可以把文件夹或 .md 文件直接拖进窗口（<kbd>Ctrl</kbd>+<kbd>O</kbd>）</p>

      <div v-if="recent.length" class="welcome__recent">
        <div class="welcome__recent-title">最近打开</div>
        <button
          v-for="item in recent"
          :key="item.path"
          class="welcome__recent-item"
          type="button"
          :title="item.path"
          @click="emit('open-recent', item.path)"
        >
          <AppIcon name="history" :size="15" />
          <span class="welcome__recent-name">{{ folderName(item.path) }}</span>
          <span class="welcome__recent-path">{{ item.path }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.welcome {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  padding: 24px;
  overflow-y: auto;
}

.welcome__card {
  width: 460px;
  max-width: 100%;
  padding: 44px 40px 32px;
  border: 1px solid var(--mdr-border);
  border-radius: 14px;
  background: var(--mdr-bg-raised);
  text-align: center;
}

.welcome__icon {
  color: var(--mdr-accent);
}

.welcome__title {
  margin: 14px 0 6px;
  color: var(--mdr-text);
  font-size: 22px;
  font-weight: 600;
}

.welcome__lead {
  margin: 0 0 24px;
  color: var(--mdr-text-secondary);
}

.welcome__primary {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 0 22px;
  border-radius: 8px;
  background: var(--mdr-accent);
  color: #fff;
  font-size: 14px;
}

.welcome__primary:hover {
  opacity: 0.88;
}

.welcome__tip {
  margin: 16px 0 0;
  color: var(--mdr-text-tertiary);
  font-size: 12px;
}

.welcome__recent {
  margin-top: 30px;
  text-align: left;
}

.welcome__recent-title {
  padding: 0 10px 6px;
  color: var(--mdr-text-tertiary);
  font-size: 12px;
}

.welcome__recent-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 38px;
  padding: 6px 10px;
  border-radius: 8px;
  color: var(--mdr-text-secondary);
  text-align: left;
}

.welcome__recent-item:hover {
  background: var(--mdr-bg-hover);
  color: var(--mdr-text);
}

.welcome__recent-name {
  flex: none;
  color: inherit;
  font-weight: 600;
}

.welcome__recent-path {
  flex: 1;
  overflow: hidden;
  color: var(--mdr-text-tertiary);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

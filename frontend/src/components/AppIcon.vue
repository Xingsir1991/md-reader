<script setup lang="ts">
// 内置图标：按名字输出一条 24×24 的描边 SVG，路径定义在 lib/icons.ts
import { computed } from 'vue'

import { ICON_PATHS, type IconName } from '@/lib/icons'

const props = withDefaults(defineProps<{ name: IconName; size?: number }>(), { size: 16 })

const paths = computed(() => ICON_PATHS[props.name].join(''))
</script>

<template>
  <svg
    class="app-icon"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
    v-html="paths"
  />
</template>

<style scoped>
.app-icon {
  flex: none;
}
</style>

<script setup lang="ts">
import { computed } from 'vue'
import { fmt } from '../store'

const props = defineProps<{
  items: { label: string; value: number; sub?: string; color?: string }[]
  unit?: string
}>()

const max = computed(() => Math.max(1, ...props.items.map((i) => i.value)))
</script>

<template>
  <div class="rank">
    <div v-for="item in items" :key="item.label" class="rank-row">
      <div class="rank-label" :title="item.label">{{ item.label }}</div>
      <div class="rank-value">{{ fmt(item.value) }} {{ unit || '' }}</div>
      <div class="rank-bar">
        <div class="rank-fill" :style="{ width: (item.value / max) * 100 + '%', background: item.color }"></div>
      </div>
      <div v-if="item.sub" class="rank-value muted" style="grid-column: 1 / -1; margin-top: -4px">{{ item.sub }}</div>
    </div>
    <div v-if="!items.length" class="empty">暂无数据</div>
  </div>
</template>

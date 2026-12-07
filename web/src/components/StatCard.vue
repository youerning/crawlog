<script setup lang="ts">
defineProps<{ label: string; value: string; sub?: string; accent?: boolean }>()
</script>

<template>
  <div class="card stat">
    <div class="stat-label">{{ label }}</div>
    <div class="stat-value" :class="{ 'stat-accent': accent }">{{ value }}</div>
    <div v-if="sub" class="stat-sub">{{ sub }}</div>
  </div>
</template>

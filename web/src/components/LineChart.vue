<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Chart, registerables, type ChartConfiguration } from 'chart.js'

Chart.register(...registerables)

type Series = { label: string; data: number[]; color: string; fill?: boolean }
const props = defineProps<{ labels: string[]; series: Series[]; stacked?: boolean; short?: boolean }>()
const el = ref<HTMLCanvasElement | null>(null)
let chart: Chart | null = null

function render() {
  if (!el.value) return
  chart?.destroy()
  const config: ChartConfiguration = {
    type: 'line',
    data: {
      labels: props.labels,
      datasets: props.series.map((s) => ({
        label: s.label,
        data: s.data,
        borderColor: s.color,
        backgroundColor: s.fill ? s.color + '22' : s.color,
        fill: !!s.fill,
        borderWidth: 2,
        pointRadius: 0,
        pointHoverRadius: 4,
        tension: 0.32,
      })),
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: { mode: 'index', intersect: false },
      plugins: {
        legend: {
          position: 'bottom',
          labels: { boxWidth: 8, boxHeight: 8, usePointStyle: true, pointStyle: 'circle', color: '#64748b', font: { size: 11 } },
        },
        tooltip: {
          backgroundColor: '#0f172a',
          padding: 10,
          cornerRadius: 8,
          titleFont: { size: 11 },
          bodyFont: { size: 11 },
        },
      },
      scales: {
        x: {
          grid: { display: false },
          ticks: { color: '#94a3b8', font: { size: 10 }, maxTicksLimit: 10 },
        },
        y: {
          beginAtZero: true,
          stacked: !!props.stacked,
          grid: { color: '#eef1f6' },
          ticks: { color: '#94a3b8', font: { size: 10 }, precision: 0 },
        },
      },
    },
  }
  chart = new Chart(el.value, config)
}

onMounted(render)
watch(() => [props.labels, props.series], render, { deep: true })
onBeforeUnmount(() => chart?.destroy())
</script>

<template>
  <div class="chart-wrap" :class="{ short }"><canvas ref="el"></canvas></div>
</template>

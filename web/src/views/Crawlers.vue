<script setup lang="ts">
import { computed } from 'vue'
import LineChart from '../components/LineChart.vue'
import StatCard from '../components/StatCard.vue'
import { fmt, kindLabel, state } from '../store'

const snap = computed(() => state.snapshot)
const c = computed(() => snap.value!.crawlers)
const labels = computed(() => c.value.timeline.map((d) => d.day.slice(5)))
const total = computed(() => c.value.verified + c.value.claimed)
const verifiedPct = computed(() => (total.value ? (c.value.verified / total.value) * 100 : 0))
const palette = ['#7c3aed', '#2563eb', '#0d9488', '#db2777', '#f59e0b', '#0891b2', '#65a30d', '#dc2626']
const productSeries = computed(() =>
  c.value.product_timeline.map((p, i) => ({
    label: p.label,
    data: p.data,
    color: p.label === '其他' ? '#94a3b8' : palette[i % palette.length],
  })),
)
</script>

<template>
  <div v-if="state.loading" class="loading">加载中…</div>
  <template v-else-if="snap">
    <div class="grid cols-4">
      <StatCard label="AI 抓取请求" :value="fmt(total)" accent sub="训练/索引 + 用户触发" />
      <StatCard label="已验证比例" :value="verifiedPct.toFixed(1) + '%'" :sub="`${fmt(c.verified)} verified · ${fmt(c.claimed)} claimed`" />
      <StatCard label="抓取产品" :value="String(c.products.length)" sub="不同 vendor / product" />
      <StatCard label="最热被抓路径" :value="c.top_paths[0] ? fmt(c.top_paths[0].hits) : '0'" :sub="c.top_paths[0]?.path || '—'" />
    </div>

    <div class="card mt-16">
      <div class="card-head"><h2 class="card-title">抓取趋势</h2><span class="card-note">按产品拆分（Top 8 + 其他）</span></div>
      <LineChart :labels="labels" :series="productSeries" />
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card">
        <div class="card-head"><h2 class="card-title">产品明细</h2><span class="card-note">Verification: UA / IP / rDNS</span></div>
        <table class="table">
          <thead>
            <tr><th>产品</th><th>类型</th><th class="num">请求</th><th class="num">页面</th><th class="num">会话</th><th>置信度</th></tr>
          </thead>
          <tbody>
            <tr v-for="p in c.products" :key="p.kind + p.product">
              <td>
                <div>{{ p.product }}</div>
                <div class="muted">{{ p.vendor || 'Unknown' }}</div>
              </td>
              <td><span class="pill ai">{{ kindLabel(p.kind) }}</span></td>
              <td class="num">{{ fmt(p.hits) }}</td>
              <td class="num">{{ fmt(p.pageviews) }}</td>
              <td class="num">{{ fmt(p.sessions) }}</td>
              <td>
                <span v-if="p.verified_hits" class="pill verified">verified {{ fmt(p.verified_hits) }}</span>
                <span v-else class="pill claimed">claimed</span>
              </td>
            </tr>
            <tr v-if="!c.products.length"><td colspan="6" class="empty">当前范围没有 AI 抓取器</td></tr>
          </tbody>
        </table>
      </div>

      <div class="card">
        <div class="card-head"><h2 class="card-title">被抓取路径</h2><span class="card-note">按请求数</span></div>
        <table class="table">
          <thead><tr><th>路径</th><th class="num">请求</th><th class="num">页面</th></tr></thead>
          <tbody>
            <tr v-for="p in c.top_paths" :key="p.path">
              <td class="path-cell mono">{{ p.path }}</td>
              <td class="num">{{ fmt(p.hits) }}</td>
              <td class="num">{{ fmt(p.pageviews) }}</td>
            </tr>
            <tr v-if="!c.top_paths.length"><td colspan="3" class="empty">暂无数据</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="banner mt-16">
      <div>
        <strong>验证规则：</strong>UA 只能证明“自称”。IP 列表快照或双向 rDNS 成功才标记为 verified；国内多数厂商（DeepSeek、Qwen、字节）没有公开 IP 清单，因此会长期停留在 claimed。运行
        <span class="mono">crawlog rules update</span> 可刷新 OpenAI / Anthropic / Perplexity / Kimi 的 IP 快照。
      </div>
    </div>
  </template>
</template>

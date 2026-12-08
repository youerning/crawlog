<script setup lang="ts">
import { computed } from 'vue'
import LineChart from '../components/LineChart.vue'
import StatCard from '../components/StatCard.vue'
import { fmt, state } from '../store'

const snap = computed(() => state.snapshot)
const r = computed(() => snap.value!.referrals)
const aiHits = computed(() => r.value.ai_only.reduce((n, x) => n + x.hits, 0))
const labels = computed(() => r.value.timeline.map((d) => d.day.slice(5)))
const trendSeries = computed(() => [
  { label: 'AI 引荐', data: r.value.timeline.map((d) => d.ai_hits), color: '#db2777', fill: true },
])
</script>

<template>
  <div v-if="state.loading" class="loading">加载中…</div>
  <template v-else-if="snap">
    <div class="grid cols-3">
      <StatCard label="AI 引荐请求" :value="fmt(aiHits)" accent sub="Referer host 或 utm_source" />
      <StatCard label="AI 来源数" :value="String(r.ai_only.length)" sub="ChatGPT / Perplexity / 豆包…" />
      <StatCard label="引荐落地页" :value="String(r.landing.length)" sub="被 AI 点击打开的页面" />
    </div>

    <div class="card mt-16">
      <div class="card-head"><h2 class="card-title">AI 引荐趋势</h2><span class="card-note">referral_kind = ai</span></div>
      <LineChart :labels="labels" :series="trendSeries" />
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card">
        <div class="card-head"><h2 class="card-title">AI 来源</h2><span class="card-note">只显示 referral_kind = ai</span></div>
        <table class="table">
          <thead><tr><th>来源</th><th class="num">请求</th><th class="num">页面</th><th class="num">会话</th></tr></thead>
          <tbody>
            <tr v-for="x in r.ai_only" :key="x.source">
              <td>{{ x.source }}</td>
              <td class="num">{{ fmt(x.hits) }}</td>
              <td class="num">{{ fmt(x.pageviews) }}</td>
              <td class="num">{{ fmt(x.sessions) }}</td>
            </tr>
            <tr v-if="!r.ai_only.length"><td colspan="4" class="empty">当前范围没有 AI 引荐</td></tr>
          </tbody>
        </table>
      </div>

      <div class="card">
        <div class="card-head"><h2 class="card-title">AI 引荐落地页</h2><span class="card-note">来自 AI 产品的页面访问</span></div>
        <table class="table">
          <thead><tr><th>路径</th><th class="num">访问</th></tr></thead>
          <tbody>
            <tr v-for="p in r.landing" :key="p.path">
              <td class="path-cell mono">{{ p.path }}</td>
              <td class="num">{{ fmt(p.hits) }}</td>
            </tr>
            <tr v-if="!r.landing.length"><td colspan="2" class="empty">暂无数据</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="card mt-16">
      <div class="card-head"><h2 class="card-title">全部来源</h2><span class="card-note">AI / 搜索引擎 / 社交</span></div>
      <table class="table">
        <thead><tr><th>来源</th><th>类型</th><th class="num">请求</th><th class="num">页面</th><th class="num">会话</th></tr></thead>
        <tbody>
          <tr v-for="x in r.sources" :key="x.source">
            <td>{{ x.source }}</td>
            <td><span class="pill" :class="x.kind === 'ai' ? 'ai' : 'muted'">{{ x.kind }}</span></td>
            <td class="num">{{ fmt(x.hits) }}</td>
            <td class="num">{{ fmt(x.pageviews) }}</td>
            <td class="num">{{ fmt(x.sessions) }}</td>
          </tr>
          <tr v-if="!r.sources.length"><td colspan="5" class="empty">Referer 为空或没有被识别为来源</td></tr>
        </tbody>
      </table>
    </div>

    <div class="banner mt-16">
      <div>
        应用内浏览器经常不发送 Referer，所以“应用访问”和“AI 引荐”是两个独立指标：前者靠 UA/应用参数，后者靠 Referer host 或
        <span class="mono">utm_source</span>。豆包的 XBridge 参数会被识别为 Doubao 来源。
      </div>
    </div>
  </template>
</template>

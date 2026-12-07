<script setup lang="ts">
import { computed } from 'vue'
import LineChart from '../components/LineChart.vue'
import RankBars from '../components/RankBars.vue'
import StatCard from '../components/StatCard.vue'
import { fmt, kindColors, kindLabel, state } from '../store'

const snap = computed(() => state.snapshot)
const totals = computed(() => snap.value!.overview.totals)
const trend = computed(() => snap.value!.overview.trend)
const labels = computed(() => trend.value.map((d) => d.day.slice(5)))
const aiCrawler = computed(() => totals.value.ai_crawler_hits + totals.value.ai_fetcher_hits)
const kinds = computed(() =>
  snap.value!.overview.kinds.map((k) => ({
    label: kindLabel(k.kind),
    value: k.hits,
    color: kindColors[k.kind],
    sub: `${fmt(k.pageviews)} pageviews · ${fmt(k.sessions)} sessions`,
  })),
)
const products = computed(() =>
  snap.value!.overview.products.slice(0, 8).map((p) => ({
    label: `${p.vendor ? p.vendor + ' · ' : ''}${p.product}`,
    value: p.hits,
    sub: `${kindLabel(p.kind)} · ${fmt(p.sessions)} sessions`,
  })),
)
const referrals = computed(() =>
  snap.value!.overview.referrals.map((r) => ({
    label: r.source,
    value: r.hits,
    sub: `${r.kind} · ${fmt(r.pageviews)} pageviews`,
    color: '#db2777',
  })),
)
</script>

<template>
  <div v-if="state.loading" class="loading">加载中…</div>
  <div v-else-if="!snap" class="empty">没有数据。先运行 <span class="mono">crawlog import</span>。</div>
  <template v-else>
    <div class="grid cols-4">
      <StatCard label="AI 抓取请求" :value="fmt(aiCrawler)" accent :sub="`训练 ${fmt(totals.ai_crawler_hits)} · 用户触发 ${fmt(totals.ai_fetcher_hits)}`" />
      <StatCard label="AI Agent / MCP" :value="fmt(totals.ai_agent_hits)" :sub="`${fmt(totals.ai_referral_hits)} 次 AI 引荐访问`" />
      <StatCard label="AI 应用会话" :value="fmt(totals.ai_app_sessions)" :sub="`${fmt(totals.sessions)} 个总会话`" />
      <StatCard label="页面访问 / 访客" :value="fmt(totals.pageviews)" :sub="`${fmt(totals.visitors)} 个访客 · ${fmt(totals.noise_hits)} 次噪音已排除`" />
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card" style="grid-column: span 2">
        <div class="card-head">
          <h2 class="card-title">访问趋势</h2>
          <span class="card-note">AI 抓取 / 其他请求 / 页面访问</span>
        </div>
        <LineChart
          :labels="labels"
          :series="[
            { label: 'AI 抓取', data: trend.map((d) => d.ai_hits), color: '#7c3aed', fill: true },
            { label: '其他请求', data: trend.map((d) => d.other_hits), color: '#94a3b8' },
            { label: '页面访问', data: trend.map((d) => d.pageviews), color: '#06b6d4' },
          ]"
        />
      </div>
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card">
        <div class="card-head"><h2 class="card-title">客户端类型</h2><span class="card-note">按请求数</span></div>
        <RankBars :items="kinds" />
      </div>
      <div class="card">
        <div class="card-head"><h2 class="card-title">AI 产品 Top</h2><span class="card-note">抓取器 / Agent / 应用</span></div>
        <RankBars :items="products" />
      </div>
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card">
        <div class="card-head"><h2 class="card-title">AI 引荐来源</h2><span class="card-note">Referer / UTM</span></div>
        <RankBars :items="referrals" />
      </div>
      <div class="card">
        <div class="card-head"><h2 class="card-title">口径说明</h2></div>
        <div class="banner">
          <div>
            <strong>AI 抓取器</strong>是训练/索引抓取（GPTBot、ClaudeBot、Bytespider）；
            <strong>AI 用户触发</strong>是回答问题时实时取页（ChatGPT-User、OAI-SearchBot）；
            <strong>AI Agent</strong> 是工具调用/MCP 客户端（WorkBuddy）；
            <strong>AI 应用</strong> 是应用内浏览器（豆包有 UA + XBridge 双证据）。
            DeepSeek 没有公开的稳定 UA 标识，只有出现证据时才归因，绝不猜。
            <div class="muted mt-16">
              噪音（Gatus、/healthz 等）默认从指标排除，只保留 7 天原始记录；页面访问已剔除静态资源与 API。
            </div>
          </div>
        </div>
      </div>
    </div>
  </template>
</template>

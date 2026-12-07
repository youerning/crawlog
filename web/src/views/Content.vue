<script setup lang="ts">
import { computed } from 'vue'
import StatCard from '../components/StatCard.vue'
import { fmt, state } from '../store'

const snap = computed(() => state.snapshot)
const c = computed(() => snap.value!.content)
const ok = computed(() => c.value.statuses.filter((s) => s.status >= 200 && s.status < 400).reduce((n, s) => n + s.hits, 0))
</script>

<template>
  <div v-if="state.loading" class="loading">加载中…</div>
  <template v-else-if="snap">
    <div class="grid cols-4">
      <StatCard label="robots.txt 请求" :value="fmt(c.robots)" accent sub="爬虫合规检查的重要信号" />
      <StatCard label="PDF 下载" :value="fmt(c.downloads)" sub="内容型下载单独统计" />
      <StatCard label="2xx / 3xx" :value="fmt(ok)" sub="成功请求" />
      <StatCard label="Top 内容" :value="c.top_paths[0] ? fmt(c.top_paths[0].hits) : '0'" :sub="c.top_paths[0]?.path || '—'" />
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card">
        <div class="card-head"><h2 class="card-title">被访问 / 被抓取路径</h2><span class="card-note">按页面访问</span></div>
        <table class="table">
          <thead><tr><th>路径</th><th class="num">访问</th><th class="num">总请求</th></tr></thead>
          <tbody>
            <tr v-for="p in c.top_paths" :key="p.path">
              <td class="path-cell mono">{{ p.path }}</td>
              <td class="num">{{ fmt(p.pageviews) }}</td>
              <td class="num">{{ fmt(p.hits) }}</td>
            </tr>
            <tr v-if="!c.top_paths.length"><td colspan="3" class="empty">暂无数据</td></tr>
          </tbody>
        </table>
      </div>

      <div class="card">
        <div class="card-head"><h2 class="card-title">状态码</h2><span class="card-note">全部 clean 请求</span></div>
        <table class="table">
          <thead><tr><th>状态</th><th class="num">请求</th></tr></thead>
          <tbody>
            <tr v-for="s in c.statuses" :key="s.status">
              <td><span class="pill" :class="s.status >= 400 ? 'rose' : 'verified'">{{ s.status }}</span></td>
              <td class="num">{{ fmt(s.hits) }}</td>
            </tr>
            <tr v-if="!c.statuses.length"><td colspan="2" class="empty">暂无数据</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="card mt-16">
      <div class="card-head"><h2 class="card-title">谁在检查 robots.txt</h2><span class="card-note">AI 爬虫的合规行为</span></div>
      <table class="table">
        <thead><tr><th>产品</th><th>类型</th><th class="num">请求</th></tr></thead>
        <tbody>
          <tr v-for="p in c.bot_robots" :key="p.kind + p.product">
            <td>{{ p.product }} <span class="muted">{{ p.vendor }}</span></td>
            <td><span class="pill ai">{{ p.kind }}</span></td>
            <td class="num">{{ fmt(p.hits) }}</td>
          </tr>
          <tr v-if="!c.bot_robots.length"><td colspan="3" class="empty">当前范围没有 AI 爬虫请求 robots.txt</td></tr>
        </tbody>
      </table>
    </div>

    <div class="banner mt-16">
      <div>
        <span class="mono">/robots.txt</span> 不会被当成噪音丢掉：它是判断 AI 爬虫是否遵守规则的关键证据。v0.2 会在此基础上做 robots.txt 合规检测与频率告警。
      </div>
    </div>
  </template>
</template>

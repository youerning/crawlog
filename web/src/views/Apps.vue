<script setup lang="ts">
import { computed } from 'vue'
import StatCard from '../components/StatCard.vue'
import { fmt, state } from '../store'

const snap = computed(() => state.snapshot)
const a = computed(() => snap.value!.apps)
const totalSessions = computed(() => a.value.products.reduce((n, p) => n + p.sessions, 0))
</script>

<template>
  <div v-if="state.loading" class="loading">加载中…</div>
  <template v-else-if="snap">
    <div class="grid cols-4">
      <StatCard label="AI 应用会话" :value="fmt(totalSessions)" accent sub="豆包 / DeepSeek / 其他" />
      <StatCard label="已识别应用" :value="String(a.products.length)" sub="UA token 或应用参数" />
      <StatCard label="未知 WebView 请求" :value="fmt(a.unknown_webview_hits)" :sub="`${fmt(a.unknown_webview_sessions)} 个会话待归因`" />
      <StatCard label="应用内页面访问" :value="fmt(a.products.reduce((n, p) => n + p.pageviews, 0))" sub="资源请求不计入" />
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card">
        <div class="card-head"><h2 class="card-title">应用明细</h2><span class="card-note">按会话</span></div>
        <table class="table">
          <thead><tr><th>应用</th><th class="num">会话</th><th class="num">页面</th><th class="num">请求</th><th>置信度</th></tr></thead>
          <tbody>
            <tr v-for="p in a.products" :key="p.product">
              <td><div>{{ p.product }}</div><div class="muted">{{ p.vendor }}</div></td>
              <td class="num">{{ fmt(p.sessions) }}</td>
              <td class="num">{{ fmt(p.pageviews) }}</td>
              <td class="num">{{ fmt(p.hits) }}</td>
              <td><span class="pill claimed">claimed</span></td>
            </tr>
            <tr v-if="!a.products.length"><td colspan="5" class="empty">当前范围没有识别到 AI 应用内浏览器</td></tr>
          </tbody>
        </table>
      </div>

      <div class="card">
        <div class="card-head"><h2 class="card-title">落地页</h2><span class="card-note">Session landing</span></div>
        <table class="table">
          <thead><tr><th>路径</th><th class="num">会话</th><th class="num">页面</th></tr></thead>
          <tbody>
            <tr v-for="p in a.landing" :key="p.path">
              <td class="path-cell mono">{{ p.path }}</td>
              <td class="num">{{ fmt(p.sessions || p.hits) }}</td>
              <td class="num">{{ fmt(p.pageviews) }}</td>
            </tr>
            <tr v-if="!a.landing.length"><td colspan="3" class="empty">暂无数据</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="grid cols-2 mt-16">
      <div class="card">
        <div class="card-head"><h2 class="card-title">应用内 Referer</h2><span class="card-note">通常为空或被应用改写</span></div>
        <table class="table">
          <thead><tr><th>Host</th><th class="num">请求</th><th class="num">页面</th></tr></thead>
          <tbody>
            <tr v-for="r in a.referer_hosts" :key="r.source">
              <td class="mono">{{ r.source }}</td>
              <td class="num">{{ fmt(r.hits) }}</td>
              <td class="num">{{ fmt(r.pageviews) }}</td>
            </tr>
            <tr v-if="!a.referer_hosts.length"><td colspan="3" class="empty">没有带 Referer 的应用请求</td></tr>
          </tbody>
        </table>
      </div>

      <div class="card">
        <div class="card-head"><h2 class="card-title">为什么只有豆包？</h2></div>
        <div class="banner">
          <div>
            豆包在 Android WebView 里保留 <span class="mono">;doubao;AppName/doubao</span>，并且 XBridge 会把落地 URL 改写成带
            <span class="mono">use_xbridge3</span> 的形式，所以有双证据。
            <div class="mt-16">
              DeepSeek、元宝、Kimi 等没有公开稳定的应用内 UA token；应用内 WebView 默认也不发送 Referer。没有证据时，它们会进入
              <strong>未知 WebView</strong>，而不是被猜测成某个产品。
            </div>
          </div>
        </div>
      </div>
    </div>
  </template>
</template>

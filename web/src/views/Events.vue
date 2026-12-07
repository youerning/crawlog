<script setup lang="ts">
import { computed, ref } from 'vue'
import { fmt, kindLabel, state } from '../store'

const snap = computed(() => state.snapshot)
const query = ref('')
const kindFilter = ref('')
const productFilter = ref('')
const copied = ref('')

const events = computed(() => snap.value?.events || [])
const kinds = computed(() => Array.from(new Set(events.value.map((e) => e.kind))).sort())
const products = computed(() => Array.from(new Set(events.value.map((e) => e.product).filter(Boolean))).sort())

const filtered = computed(() =>
  events.value.filter((e) => {
    if (kindFilter.value && e.kind !== kindFilter.value) return false
    if (productFilter.value && e.product !== productFilter.value) return false
    if (query.value) {
      const q = query.value.toLowerCase()
      const hay = `${e.path} ${e.ua} ${e.referer} ${e.product} ${e.ip}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  }),
)

function formatTs(ts: string) {
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ts
  return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = text
    setTimeout(() => (copied.value = ''), 1200)
  } catch {
    /* clipboard unavailable in some file:// contexts */
  }
}
</script>

<template>
  <div v-if="state.loading" class="loading">加载中…</div>
  <template v-else-if="snap">
    <div class="card">
      <div class="card-head">
        <h2 class="card-title">最新事件</h2>
        <span class="card-note">最多 200 条 clean 事件 · 共 {{ fmt(snap.events.length) }} 条</span>
      </div>
      <div class="filters">
        <input v-model="query" class="input" placeholder="搜索 path / UA / referer / IP…" />
        <select v-model="kindFilter" class="select">
          <option value="">全部类型</option>
          <option v-for="k in kinds" :key="k" :value="k">{{ kindLabel(k) }}</option>
        </select>
        <select v-model="productFilter" class="select">
          <option value="">全部产品</option>
          <option v-for="p in products" :key="p" :value="p">{{ p }}</option>
        </select>
      </div>
      <table class="table">
        <thead>
          <tr><th>时间</th><th>站点 / 路径</th><th>类型 / 产品</th><th>状态</th><th>IP</th><th>来源</th><th>UA</th></tr>
        </thead>
        <tbody>
          <tr v-for="e in filtered" :key="e.ts + e.path + e.ip">
            <td class="mono" style="white-space: nowrap">{{ formatTs(e.ts) }}</td>
            <td>
              <div class="path-cell mono">{{ e.path }}</div>
              <div class="muted">{{ e.site }} · {{ e.host }}</div>
            </td>
            <td>
              <span class="pill ai">{{ kindLabel(e.kind) }}</span>
              <div class="muted" style="margin-top: 3px">{{ e.vendor }} {{ e.product }}</div>
            </td>
            <td>
              <span class="pill" :class="e.status >= 400 ? 'rose' : 'verified'">{{ e.status }}</span>
              <span v-if="e.pageview" class="pill muted" style="margin-left: 3px">PV</span>
            </td>
            <td class="mono">{{ e.ip }}</td>
            <td>
              <span v-if="e.referral_source" class="pill" :class="e.referral_kind === 'ai' ? 'ai' : 'muted'">{{ e.referral_source }}</span>
              <span v-else class="muted">—</span>
            </td>
            <td class="ua-cell mono" :title="e.ua">{{ e.ua }}</td>
          </tr>
          <tr v-if="!filtered.length"><td colspan="7" class="empty">没有匹配的事件</td></tr>
        </tbody>
      </table>
    </div>

    <div class="card mt-16">
      <div class="card-head"><h2 class="card-title">未识别 UA</h2><span class="card-note">规则库的增长入口：确认身份后加入 rules.yaml</span></div>
      <table class="table">
        <thead><tr><th>UA</th><th>当前归类</th><th class="num">页面</th><th class="num">请求</th><th>最近出现</th><th></th></tr></thead>
        <tbody>
          <tr v-for="u in snap.unknown" :key="u.ua">
            <td class="ua-cell mono" :title="u.ua">{{ u.ua || '(empty)' }}</td>
            <td><span class="pill muted">{{ kindLabel(u.kind) }}</span></td>
            <td class="num">{{ fmt(u.pageviews) }}</td>
            <td class="num">{{ fmt(u.hits) }}</td>
            <td class="mono">{{ u.last_day }}</td>
            <td><button class="pill" style="cursor: pointer" @click="copy(u.ua)">{{ copied === u.ua ? '已复制' : '复制 UA' }}</button></td>
          </tr>
          <tr v-if="!snap.unknown.length"><td colspan="6" class="empty">没有未识别 UA</td></tr>
        </tbody>
      </table>
    </div>
  </template>
</template>

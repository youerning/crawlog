<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { refresh, setDays, setSite, state } from './store'

const route = useRoute()
const title = computed(() => (route.meta.label as string) || '概览')
const rangeLabel = computed(() => {
  if (!state.snapshot) return '加载中'
  const { min_day, max_day } = state.snapshot.meta
  return `${min_day || '—'} → ${max_day || '—'}`
})
const sites = computed(() => state.snapshot?.meta.sites || [])
const ruleVersion = computed(() => state.snapshot?.meta.rules_version || '—')

onMounted(refresh)
</script>

<template>
  <div class="app">
    <aside class="sidebar">
      <div>
        <div class="brand">
          <div class="brand-mark">C</div>
          <div>
            <div class="brand-name">crawlog</div>
            <div class="brand-sub">AI crawler &amp; visitor analytics</div>
          </div>
        </div>
        <nav class="nav">
          <router-link to="/"><span class="nav-dot"></span>概览</router-link>
          <router-link to="/crawlers"><span class="nav-dot"></span>AI 抓取器</router-link>
          <router-link to="/apps"><span class="nav-dot"></span>AI 应用</router-link>
          <router-link to="/referrals"><span class="nav-dot"></span>AI 引荐</router-link>
          <router-link to="/content"><span class="nav-dot"></span>内容与抓取</router-link>
          <router-link to="/events"><span class="nav-dot"></span>事件与未知 UA</router-link>
        </nav>
      </div>
      <div class="sidebar-foot">
        <div v-if="state.staticMode" class="static-badge">静态报告</div>
        <div>rules {{ ruleVersion }}</div>
        <div>raw 90d · noise 7d</div>
        <div>IP 默认脱敏</div>
      </div>
    </aside>

    <main class="main">
      <div class="topbar">
        <div>
          <h1 class="page-title">{{ title }}</h1>
          <div class="page-sub">
            {{ rangeLabel }} · {{ state.snapshot?.meta.total_events?.toLocaleString('en-US') || 0 }} 条入库事件
            · 站点 {{ state.site || '全部' }}
          </div>
        </div>
        <div class="controls">
          <select
            class="select"
            :disabled="state.staticMode"
            :title="state.staticMode ? '静态报告不支持切换站点；请使用 crawlog serve' : ''"
            :value="state.site"
            @change="setSite(($event.target as HTMLSelectElement).value)"
          >
            <option value="">全部站点</option>
            <option v-for="s in sites" :key="s" :value="s">{{ s }}</option>
          </select>
          <div class="seg">
            <button
              v-for="d in [7, 30, 90]"
              :key="d"
              :disabled="state.staticMode"
              :title="state.staticMode ? '静态报告不支持切换时间范围；请使用 crawlog serve' : ''"
              :class="{ active: state.days === d }"
              @click="setDays(d)"
            >
              {{ d }} 天
            </button>
            <button
              :disabled="state.staticMode"
              :title="state.staticMode ? '静态报告不支持切换时间范围；请使用 crawlog serve' : ''"
              :class="{ active: state.days === 0 }"
              @click="setDays(0)"
            >
              全部
            </button>
          </div>
        </div>
      </div>

      <div v-if="state.staticMode" class="banner static-hint">
        <div>
          <strong>静态报告</strong>：数据范围固定为生成时的快照（当前为全部站点、全部时间）。
          站点/时间选择器不可用；需要交互筛选请运行
          <span class="mono">crawlog serve -config crawlog.yaml</span> 并打开对应地址。
        </div>
      </div>

      <div v-if="state.error" class="error">加载失败：{{ state.error }}</div>
      <router-view v-else />
    </main>
  </div>
</template>

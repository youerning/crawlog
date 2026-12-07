import { reactive } from 'vue'
import type { Snapshot } from './types'

const staticData = window.__CRAWLOG_DATA__ as Snapshot | undefined

export const state = reactive({
  snapshot: null as Snapshot | null,
  loading: true,
  error: '',
  site: '',
  days: staticData ? 0 : 30,
  staticMode: !!staticData,
})

export async function refresh() {
  if (staticData) {
    state.snapshot = staticData
    state.loading = false
    return
  }
  state.loading = true
  state.error = ''
  try {
    const q = new URLSearchParams()
    if (state.days === 0) q.set('range', 'all')
    else q.set('days', String(state.days))
    if (state.site) q.set('site', state.site)
    const res = await fetch(`/api/snapshot?${q.toString()}`)
    if (!res.ok) throw new Error(`${res.status} ${res.statusText}`)
    state.snapshot = (await res.json()) as Snapshot
  } catch (err) {
    state.error = err instanceof Error ? err.message : String(err)
  } finally {
    state.loading = false
  }
}

export function setSite(site: string) {
  state.site = site
  refresh()
}

export function setDays(days: number) {
  state.days = days
  refresh()
}

export const kindLabels: Record<string, string> = {
  ai_crawler: 'AI 训练/索引抓取',
  ai_fetcher: 'AI 用户触发抓取',
  ai_agent: 'AI Agent / MCP',
  ai_app: 'AI 应用内浏览器',
  other_inapp: '其他 App 内浏览器',
  other_bot: '其他爬虫',
  human: '人类访客',
  unknown: '未知',
}

export const kindColors: Record<string, string> = {
  ai_crawler: '#7c3aed',
  ai_fetcher: '#2563eb',
  ai_agent: '#0d9488',
  ai_app: '#db2777',
  other_inapp: '#f59e0b',
  other_bot: '#64748b',
  human: '#94a3b8',
  unknown: '#cbd5e1',
}

export function kindLabel(kind: string) {
  return kindLabels[kind] || kind
}

export function fmt(n: number | undefined | null) {
  if (n === undefined || n === null) return '0'
  if (n >= 1_000_000) return (n / 1_000_000).toFixed(1) + 'M'
  if (n >= 10_000) return (n / 1_000).toFixed(1) + 'k'
  return n.toLocaleString('en-US')
}

export function pct(part: number, total: number) {
  if (!total) return '0%'
  return ((part / total) * 100).toFixed(1) + '%'
}

export interface Snapshot {
  meta: Meta
  overview: Overview
  crawlers: Crawlers
  apps: Apps
  referrals: Referrals
  content: Content
  events: EventRow[]
  unknown: UnknownUA[]
}

export interface Meta {
  generated_at: string
  rules_version: string
  sites: string[]
  min_day: string
  max_day: string
  total_events: number
}

export interface Totals {
  hits: number
  pageviews: number
  sessions: number
  visitors: number
  ai_crawler_hits: number
  ai_fetcher_hits: number
  ai_agent_hits: number
  ai_app_sessions: number
  ai_referral_hits: number
  noise_hits: number
}

export interface DayPoint {
  day: string
  ai_hits: number
  other_hits: number
  pageviews: number
  sessions: number
}

export interface KindStat {
  kind: string
  hits: number
  pageviews: number
  sessions: number
}

export interface ProductStat {
  kind: string
  vendor: string
  product: string
  confidence?: string
  hits: number
  verified_hits: number
  claimed_hits: number
  pageviews: number
  sessions: number
}

export interface PathStat {
  path: string
  hits: number
  pageviews: number
  sessions: number
}

export interface SourceStat {
  source: string
  kind: string
  hits: number
  pageviews: number
  sessions: number
}

export interface TrendSeries {
  label: string
  data: number[]
}

export interface Overview {
  totals: Totals
  trend: DayPoint[]
  kinds: KindStat[]
  products: ProductStat[]
  referrals: SourceStat[]
}

export interface Crawlers {
  products: ProductStat[]
  top_paths: PathStat[]
  timeline: DayPoint[]
  product_timeline: TrendSeries[]
  verified: number
  claimed: number
}

export interface Apps {
  products: ProductStat[]
  landing: PathStat[]
  referer_hosts: SourceStat[]
  unknown_webview_hits: number
  unknown_webview_sessions: number
}

export interface Referrals {
  sources: SourceStat[]
  landing: PathStat[]
  ai_only: SourceStat[]
  timeline: DayPoint[]
}

export interface StatusStat {
  status: number
  hits: number
}

export interface Content {
  top_paths: PathStat[]
  statuses: StatusStat[]
  robots: number
  bot_robots: ProductStat[]
  downloads: number
}

export interface EventRow {
  ts: string
  site: string
  host: string
  path: string
  method: string
  status: number
  bytes: number
  ip: string
  ua: string
  referer: string
  referral_source: string
  referral_kind: string
  kind: string
  vendor: string
  product: string
  confidence: string
  pageview: boolean
}

export interface UnknownUA {
  ua: string
  kind: string
  hits: number
  pageviews: number
  last_day: string
}

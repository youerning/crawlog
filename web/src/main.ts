import { createApp } from 'vue'
import { createRouter, createWebHashHistory } from 'vue-router'
import App from './App.vue'
import Overview from './views/Overview.vue'
import Crawlers from './views/Crawlers.vue'
import Apps from './views/Apps.vue'
import Referrals from './views/Referrals.vue'
import Content from './views/Content.vue'
import Events from './views/Events.vue'
import './style.css'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', name: 'overview', component: Overview, meta: { label: '概览' } },
    { path: '/crawlers', name: 'crawlers', component: Crawlers, meta: { label: 'AI 抓取器' } },
    { path: '/apps', name: 'apps', component: Apps, meta: { label: 'AI 应用' } },
    { path: '/referrals', name: 'referrals', component: Referrals, meta: { label: 'AI 引荐' } },
    { path: '/content', name: 'content', component: Content, meta: { label: '内容与抓取' } },
    { path: '/events', name: 'events', component: Events, meta: { label: '事件与未知 UA' } },
  ],
})

createApp(App).use(router).mount('#app')

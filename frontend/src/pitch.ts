import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHashHistory, RouterView } from 'vue-router'
import DemoView from './views/DemoView.vue'
import FinanceView from './views/FinanceView.vue'
import type { Scenario } from './services/demo'
import './style.css'

declare const __PITCH_CATALOG__: Scenario[]
const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/demo', component: DemoView, props: { offlineCatalog: __PITCH_CATALOG__ } },
    { path: '/demo/finance', component: FinanceView },
    { path: '/:pathMatch(.*)*', redirect: '/demo' },
  ],
  scrollBehavior: () => ({ top: 0 }),
})
createApp(RouterView).use(createPinia()).use(router).mount('#app')

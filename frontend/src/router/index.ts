import { createRouter, createWebHistory } from 'vue-router'

import HomeView from '@/views/HomeView.vue'
import EventView from '@/views/EventView.vue'
import CauseDetailView from '@/views/CauseDetailView.vue'
import ChatView from '@/views/ChatView.vue'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior() {
    return { left: 0, top: 0 }
  },
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/event', name: 'event', component: EventView },
    { path: '/event/causes/:slug', name: 'cause-detail', component: CauseDetailView },
    { path: '/chat', name: 'chat', component: ChatView },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

export default router

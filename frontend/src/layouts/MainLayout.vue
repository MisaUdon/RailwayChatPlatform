<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Monitor, ChatDotRound, HomeFilled } from '@element-plus/icons-vue'

import FloatingAIWidget from '@/components/FloatingAIWidget.vue'

const route = useRoute()
const router = useRouter()

const activeIndex = computed(() => (route.path.startsWith('/event') ? '/event' : route.path))
const showFloatingAI = computed(() => route.path.startsWith('/event'))

const navigate = (path: string) => {
  if (route.path !== path) {
    void router.push(path)
  }
}
</script>

<template>
  <el-container class="app-shell" :class="{ 'chat-route': route.path === '/chat', 'home-route': route.path === '/' }">
    <el-header class="app-header">
      <RouterLink class="brand" to="/">
        <img class = "brand-logo" src = "@/assets/BJTU.png" alt = "logo"/>
        <span>
          <strong>高铁安全智能科普平台</strong>
          <small>北京交通大学 - 高速铁路信息化课程小组</small>
        </span>
      </RouterLink>

      <el-menu mode="horizontal" :default-active="activeIndex" :ellipsis="false" class="nav-menu" @select="navigate">
        <el-menu-item index="/"><el-icon><HomeFilled /></el-icon>首页</el-menu-item>
        <el-menu-item index="/event"><el-icon><Monitor /></el-icon>事件分析专题</el-menu-item>
        <el-menu-item index="/chat"><el-icon><ChatDotRound /></el-icon>智能问答</el-menu-item>
      </el-menu>
    </el-header>

    <el-main class="app-main"><slot /></el-main>
    <FloatingAIWidget v-if="showFloatingAI" />
  </el-container>
</template>

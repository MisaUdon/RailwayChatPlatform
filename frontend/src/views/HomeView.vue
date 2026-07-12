<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Location } from '@element-plus/icons-vue'
import railwayOverviewVideo from '@/assets/railway-overview.mp4'

const route = useRoute()
const overviewVideo = ref<HTMLVideoElement>()

const highlights = [
  { label: '事故主线', value: '断轨未识别，脱轨侵限并引发对向碰撞' },
  { label: '复盘主题', value: '结构追溯、维护闭环、告警验证、应急联动' },
  { label: '技术方向', value: '数字孪生、轨道PHM、告警V&V、5G-R智能体' },
]

const pauseOverviewVideo = () => {
  overviewVideo.value?.pause()
}

watch(
  () => route.path,
  (path) => {
    if (path !== '/') pauseOverviewVideo()
  },
)

onBeforeUnmount(pauseOverviewVideo)
</script>

<template>
  <section class="home-hero">
    <div class="hero-copy">
      <h1>高速铁路信息化技术<br>科普平台</h1>
      <p>
        基于高速铁路事故，配备智能体交互以及高速铁路信息化技术可视化。
      </p>
      <div class="hero-actions">
        <RouterLink to="/event" custom v-slot="{ navigate }">
          <el-button type="primary" size="large" plain @click="navigate">查看事故专题</el-button>
        </RouterLink>
        <RouterLink to="/chat" custom v-slot="{ navigate }">
          <el-button size="large" plain @click="navigate">进入智能问答</el-button>
        </RouterLink>
      </div>
    </div>

    <div class="hero-panel" aria-label="事故分析概览">
      <div class="hero-panel-head">
        <el-icon><Location /></el-icon>
        <span>Adamuz 事故复盘</span>
      </div>
      <div class="track-map home-video-frame">
        <video
          ref="overviewVideo"
          :src="railwayOverviewVideo"
          autoplay
          loop
          controls
          playsinline
          preload="metadata"
          aria-label="高速铁路运行场景视频"
        ></video>
      </div>
      <div class="hero-metrics">
        <div v-for="item in highlights" :key="item.label">
          <span>{{ item.label }}</span>
          <strong>{{ item.value }}</strong>
        </div>
      </div>
    </div>
  </section>

</template>

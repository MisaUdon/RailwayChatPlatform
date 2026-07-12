<script setup lang="ts">
import { computed, defineAsyncComponent, type Component } from 'vue'
import { Connection, InfoFilled } from '@element-plus/icons-vue'

import type { TechVisualization } from '@/data/content'
const props = defineProps<{ visualization: TechVisualization }>()

const labs: Record<TechVisualization['kind'], Component> = {
  twin: defineAsyncComponent(() => import('./DigitalTwinLab.vue')),
  phm: defineAsyncComponent(() => import('./PHMHealthLab.vue')),
  warning: defineAsyncComponent(() => import('./WarningRulesLab.vue')),
  emergency: defineAsyncComponent(() => import('./EmergencyResponseLab.vue')),
}

const activeLab = computed(() => labs[props.visualization.kind])
</script>

<template>
  <section class="risk-lab" :class="`risk-lab-${visualization.kind}`">
    <header class="risk-lab-header">
      <div class="risk-lab-heading">
        <span class="risk-lab-icon"><el-icon><Connection /></el-icon></span>
        <div>
          <el-tag size="small" effect="plain">虚拟情景实验</el-tag>
          <h3>{{ visualization.title }}</h3>
          <p>{{ visualization.description }}</p>
        </div>
      </div>
    </header>

    <component :is="activeLab" :visualization="visualization" />

    <footer class="risk-lab-note">
      <el-icon><InfoFilled /></el-icon>
      <span>场景参数和演算结果用于解释技术机制，不代表事故调查结论或真实铁路系统性能。</span>
    </footer>
  </section>
</template>

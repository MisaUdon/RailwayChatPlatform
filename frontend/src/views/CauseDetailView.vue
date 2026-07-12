<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft, Connection, DataLine, MagicStick, Reading, Tickets } from '@element-plus/icons-vue'

import { findCause } from '@/data/content'

const route = useRoute()
const cause = computed(() => findCause(String(route.params.slug)))
</script>

<template>
  <section v-if="cause" class="page-section cause-detail-page">
    <RouterLink to="/event" custom v-slot="{ navigate }">
      <el-button :icon="ArrowLeft" text @click="navigate">返回事故专题</el-button>
    </RouterLink>

    <header class="detail-masthead">
      <div class="page-heading detail-heading">
        <el-tag type="danger" effect="dark">原因详情</el-tag>
        <h1>{{ cause.title }}</h1>
        <p>{{ cause.summary }}</p>
      </div>
    </header>

    <section class="detail-role-panel">
      <div class="detail-role-title">
        <div class="panel-title">
          <el-icon><DataLine /></el-icon>
          <strong>事故作用</strong>
        </div>
      </div>
      <p class="body-copy">{{ cause.accidentRole }}</p>
    </section>

    <section class="solution-brief">
      <div class="solution-brief-title">
        <div class="panel-title">
          <el-icon><MagicStick /></el-icon>
          <strong>解决方案</strong>
        </div>
        <div class="tag-row">
          <el-tag v-for="tag in cause.tags" :key="tag">{{ tag }}</el-tag>
        </div>
      </div>
      <div class="solution-brief-copy">
        <p>{{ cause.solution }}</p>
      </div>
    </section>

    <div class="detail-support-grid">
      <section class="info-panel">
        <div class="panel-title">
          <el-icon><Tickets /></el-icon>
          <strong>资料依据</strong>
        </div>
        <ul class="evidence-list">
          <li v-for="item in cause.sourceBasis" :key="item">{{ item }}</li>
        </ul>
      </section>

      <section class="info-panel">
        <div class="panel-title">
          <el-icon><Reading /></el-icon>
          <strong>证据关注点</strong>
        </div>
        <ul class="evidence-list columns">
          <li v-for="item in cause.evidenceFocus" :key="item">{{ item }}</li>
        </ul>
      </section>
    </div>

    <section v-for="tech in cause.technologies" :key="tech.title" class="tech-section">
      <div class="section-heading">
        <el-tag type="primary" effect="dark">关键技术</el-tag>
        <h2>{{ tech.title }}</h2>
        <p>{{ tech.courseAnchor }}</p>
      </div>

      <div class="tech-content-grid">
        <div class="tech-explanation-list">
          <section class="tech-explanation-row">
            <strong>发展</strong>
            <p>{{ tech.development }}</p>
          </section>
          <section class="tech-explanation-row">
            <strong>原理</strong>
            <p>{{ tech.principle }}</p>
          </section>
          <section class="tech-explanation-row">
            <strong>作用</strong>
            <p>{{ tech.role }}</p>
          </section>
        </div>
        <section class="info-panel application-panel">
          <div class="application-panel-heading">
            <strong>应用</strong>
          </div>
          <ul class="application-list">
            <li v-for="item in tech.applications" :key="item">{{ item }}</li>
          </ul>
        </section>
      </div>

      <section v-if="tech.visualization" class="info-panel visual-card" :class="`visual-${tech.visualization.kind}`">
        <div class="panel-title">
          <el-icon><Connection /></el-icon>
          <strong>{{ tech.visualization.title }}</strong>
        </div>
        <p class="body-copy">{{ tech.visualization.description }}</p>

        <div class="flow-visual">
          <div v-for="(stage, index) in tech.visualization.stages" :key="stage" class="flow-node">
            <span>{{ String(index + 1).padStart(2, '0') }}</span>
            <strong>{{ stage }}</strong>
          </div>
        </div>

        <div v-if="tech.visualization.metrics.length" class="impact-visual">
          <div v-for="metric in tech.visualization.metrics" :key="metric.label" class="impact-row">
            <div class="impact-label">
              <strong>{{ metric.label }}</strong>
              <small>{{ metric.note }}</small>
            </div>
            <div class="impact-bar" :aria-label="`${metric.label} ${metric.value}%`">
              <span :style="{ width: `${metric.value}%` }"></span>
            </div>
            <b>{{ metric.value }}%</b>
          </div>
        </div>
      </section>
    </section>
  </section>

  <section v-else class="page-section">
    <el-result icon="warning" title="未找到原因详情" sub-title="请返回事故专题选择一个潜在原因。">
      <template #extra>
        <RouterLink to="/event" custom v-slot="{ navigate }">
          <el-button type="primary" @click="navigate">返回事故专题</el-button>
        </RouterLink>
      </template>
    </el-result>
  </section>
</template>

<script setup lang="ts">
import { ArrowRight, DataLine, DocumentChecked } from '@element-plus/icons-vue'

import { causeSolutions, incidentFacts, incidentOverview, incidentTimeline } from '@/data/content'
</script>

<template>
  <section class="page-section event-page">
    <div class="page-heading event-heading">
      <el-tag type="warning" effect="dark">事故专题</el-tag>
      <h1>{{ incidentOverview.title }}</h1>
      <p>{{ incidentOverview.summary }}</p>
    </div>

    <section class="cause-section">
      <div class="section-heading event-cause-heading">
        <el-tag type="danger" effect="dark">潜在原因与解决方案</el-tag>
        <h2>四条风险链路，对应四组信息化治理能力</h2>
      </div>

      <div class="cause-grid">
        <RouterLink v-for="cause in causeSolutions" :key="cause.slug" class="cause-card" :to="`/event/causes/${cause.slug}`">
          <div class="cause-card-top">
            <h3>{{ cause.title }}</h3>
            <el-icon><ArrowRight /></el-icon>
          </div>
          <p>{{ cause.cardSummary }}</p>
          <div class="tag-row">
            <el-tag v-for="tag in cause.tags" :key="tag" size="small">{{ tag }}</el-tag>
          </div>
        </RouterLink>
      </div>
    </section>

    <section class="event-review-section">
      <div class="section-heading event-review-heading">
        <h2>事故事实与复盘时间线</h2>
        <p>{{ incidentOverview.disclaimer }}</p>
      </div>

      <div class="content-grid two-columns">
        <section class="info-panel">
          <div class="panel-title">
            <el-icon><DocumentChecked /></el-icon>
            <strong>关键事实</strong>
          </div>
          <div class="fact-list">
            <div v-for="fact in incidentFacts" :key="fact.label" class="fact-list-item">
              <span>{{ fact.label }}</span>
              <p>{{ fact.value }}</p>
              <small v-if="fact.note">{{ fact.note }}</small>
            </div>
          </div>
        </section>

        <section class="info-panel">
          <div class="panel-title">
            <el-icon><DataLine /></el-icon>
            <strong>信息化复盘时间线</strong>
          </div>
          <el-timeline>
            <el-timeline-item v-for="item in incidentTimeline" :key="item.title" :timestamp="item.time" placement="top">
              <h3>{{ item.title }}</h3>
              <p>{{ item.detail }}</p>
            </el-timeline-item>
          </el-timeline>
        </section>
      </div>
    </section>
  </section>
</template>

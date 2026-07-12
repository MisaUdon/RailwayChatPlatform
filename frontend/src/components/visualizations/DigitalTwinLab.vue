<script setup lang="ts">
import { computed, ref } from 'vue'
import { Aim, CircleCheck, Link, View } from '@element-plus/icons-vue'

import type { TechVisualization } from '@/data/content'
import RailScenarioCanvas from './RailScenarioCanvas.vue'

defineProps<{ visualization: TechVisualization }>()

const defectLocation = ref(54)
const severity = ref(46)
const completeness = ref(75)
const inspectionCoverage = ref(68)
const sensorOnline = ref(75)
const activeStage = ref(0)

const stages = [
  { label: '实体构件', detail: '识别焊缝 W-17，并绑定唯一数字身份。' },
  { label: '施工追溯', detail: '关联材料批次、焊接工艺和验收记录。' },
  { label: '检测归档', detail: '调取超声波形、几何数据和历史结论。' },
  { label: '实时感知', detail: '叠加轨道电压、振动与车辆响应。' },
  { label: '闭环工单', detail: '聚合证据并将风险推送到责任岗位。' },
]

const traceScore = computed(() => Math.round(
  completeness.value * 0.38 + inspectionCoverage.value * 0.34 + sensorOnline.value * 0.28,
))

const outcome = computed(() => {
  if (traceScore.value >= 82) return { level: 'normal', title: '形成完整追溯链', detail: '异常已定位到焊缝 W-17，可生成带原始证据的闭环工单。' }
  if (traceScore.value >= 58) return { level: 'warning', title: '需要人工复核', detail: '能够定位区段，但部分施工或实时数据不足，无法自动闭环。' }
  return { level: 'danger', title: '无法锁定具体构件', detail: '数据链断裂，异常只能停留在区段层面。' }
})

const sceneState = computed(() => ({
  location: defectLocation.value,
  severity: severity.value,
  completeness: completeness.value,
  inspectionCoverage: inspectionCoverage.value,
  sensorOnline: sensorOnline.value,
  activeStage: activeStage.value,
}))

const applyPreset = (preset: 'fragmented' | 'inspection' | 'closed') => {
  if (preset === 'fragmented') {
    severity.value = 68
    completeness.value = 25
    inspectionCoverage.value = 35
    sensorOnline.value = 25
  } else if (preset === 'inspection') {
    severity.value = 46
    completeness.value = 75
    inspectionCoverage.value = 68
    sensorOnline.value = 75
  } else {
    severity.value = 32
    completeness.value = 100
    inspectionCoverage.value = 96
    sensorOnline.value = 100
  }
}
</script>

<template>
  <div class="scenario-lab twin-scenario">
    <div class="scenario-stage">
      <RailScenarioCanvas mode="twin" :state="sceneState" label="数字孪生缺陷追踪虚拟铁路场景" />
      <div class="scene-hud scene-hud-top">
        <span><el-icon><Aim /></el-icon> 焊缝 W-17</span>
        <strong>缺陷 {{ severity }}%</strong>
      </div>
      <div class="scene-hud scene-hud-bottom">
        <span>追溯可信度</span>
        <strong>{{ traceScore }}%</strong>
        <i><b :style="{ width: `${traceScore}%` }"></b></i>
      </div>
    </div>

    <aside class="scenario-controls" aria-label="数字孪生情景参数">
      <div class="scenario-control-head">
        <div>
          <span>情景参数</span>
          <strong>缺陷追踪实验</strong>
        </div>
        <el-icon><View /></el-icon>
      </div>
      <div class="preset-row">
        <el-button size="small" @click="applyPreset('fragmented')">数据断裂</el-button>
        <el-button size="small" @click="applyPreset('inspection')">当前状态</el-button>
        <el-button size="small" @click="applyPreset('closed')">完整闭环</el-button>
      </div>
      <label class="scenario-range">
        <span>缺陷位置 <b>{{ defectLocation }}%</b></span>
        <el-slider v-model="defectLocation" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>缺陷严重程度 <b>{{ severity }}%</b></span>
        <el-slider v-model="severity" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>数字档案完整度 <b>{{ completeness }}%</b></span>
        <el-slider v-model="completeness" :step="25" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>检测数据覆盖率 <b>{{ inspectionCoverage }}%</b></span>
        <el-slider v-model="inspectionCoverage" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>传感器在线率 <b>{{ sensorOnline }}%</b></span>
        <el-slider v-model="sensorOnline" :step="25" :show-tooltip="false" />
      </label>
    </aside>

    <div class="scenario-storyline" role="list" aria-label="数字孪生追溯阶段">
      <button
        v-for="(stage, index) in stages"
        :key="stage.label"
        type="button"
        :class="{ active: activeStage === index }"
        :aria-pressed="activeStage === index"
        @click="activeStage = index"
      >
        <span>{{ index + 1 }}</span>
        <strong>{{ stage.label }}</strong>
      </button>
    </div>

    <div class="scenario-feedback" :class="`feedback-${outcome.level}`" aria-live="polite">
      <el-icon><CircleCheck /></el-icon>
      <div>
        <span>{{ stages[activeStage].label }}</span>
        <strong>{{ stages[activeStage].detail }}</strong>
      </div>
      <div class="feedback-outcome">
        <span><el-icon><Link /></el-icon> {{ outcome.title }}</span>
        <p>{{ outcome.detail }}</p>
      </div>
    </div>
  </div>
</template>

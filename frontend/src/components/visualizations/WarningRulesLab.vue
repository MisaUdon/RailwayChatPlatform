<script setup lang="ts">
import { computed, ref } from 'vue'
import { Bell, CircleClose, Select } from '@element-plus/icons-vue'

import type { TechVisualization } from '@/data/content'
import RailScenarioCanvas from './RailScenarioCanvas.vue'

defineProps<{ visualization: TechVisualization }>()

const voltage = ref(1.5)
const baseline = ref(2)
const duration = ref(8)
const adjacent = ref(true)
const noise = ref(12)
const hardThreshold = ref(0.78)
const requiredRules = ref(2)
const mode = ref<'single' | 'multi'>('single')
const progress = ref(42)

const dropPercent = computed(() => Math.max(0, Math.round(((baseline.value - voltage.value) / baseline.value) * 100)))
const criteria = computed(() => [
  { id: 'absolute', label: '低于硬阈值', met: voltage.value <= hardThreshold.value },
  { id: 'drop', label: '较基线下降 20%', met: dropPercent.value >= 20 },
  { id: 'duration', label: '异常持续 1 小时', met: duration.value >= 1 },
  { id: 'adjacent', label: '邻区关联异常', met: adjacent.value },
])
const metCount = computed(() => criteria.value.slice(1).filter((item) => item.met).length)
const alert = computed(() => mode.value === 'single' ? criteria.value[0].met : metCount.value >= requiredRules.value)
const signalQuality = computed(() => Math.max(32, 100 - noise.value * 2))
const remainingWindow = computed(() => Math.max(0, Math.round((100 - progress.value) * 0.42)))
const resultType = computed(() => {
  const actualRisk = dropPercent.value >= 20 && duration.value >= 1
  if (alert.value && actualRisk) return { level: 'normal', title: '提前识别弱异常', detail: `系统保留约 ${remainingWindow.value} 秒处置窗口。` }
  if (!alert.value && actualRisk) return { level: 'danger', title: '发生漏报', detail: '异常持续存在，但当前规则没有进入主动处置闭环。' }
  if (alert.value && !actualRisk) return { level: 'warning', title: '可能产生误报', detail: '规则过于敏感，需要通过更多正常样本进行验证。' }
  return { level: 'normal', title: '保持正常监测', detail: '当前信号没有满足风险组合条件。' }
})

const sceneState = computed(() => ({
  progress: progress.value,
  alert: alert.value,
  voltage: voltage.value,
  adjacent: adjacent.value,
}))

const wavePoints = computed(() => Array.from({ length: 34 }, (_, index) => {
  const x = index * 10
  const anomaly = index > 10 ? (baseline.value - voltage.value) * 18 : 0
  const y = 38 + Math.sin(index * 0.85) * noise.value * 0.22 + anomaly
  return `${x},${Math.min(72, Math.max(10, y))}`
}).join(' '))

const applyPreset = (preset: 'normal' | 'weak' | 'hard') => {
  if (preset === 'normal') {
    voltage.value = 1.96; duration.value = 0; adjacent.value = false; noise.value = 10; progress.value = 22
  } else if (preset === 'weak') {
    voltage.value = 1.5; duration.value = 8; adjacent.value = true; noise.value = 12; progress.value = 42
  } else {
    voltage.value = 0.7; duration.value = 3; adjacent.value = true; noise.value = 8; progress.value = 68
  }
}
</script>

<template>
  <div class="scenario-lab warning-scenario">
    <div class="scenario-stage warning-stage">
      <RailScenarioCanvas mode="warning" :state="sceneState" label="V与V预警规则验证虚拟铁路场景" />
      <div class="scene-hud scene-hud-top">
        <span>列车距异常区段</span>
        <strong>{{ remainingWindow }} 秒</strong>
      </div>
      <div class="waveform-overlay">
        <div>
          <span>轨道电路实时信号</span>
          <strong>{{ voltage.toFixed(2) }} V</strong>
        </div>
        <svg viewBox="0 0 330 82" role="img" aria-label="轨道电路电压实时波形">
          <line x1="0" y1="62" x2="330" y2="62" />
          <polyline :points="wavePoints" />
        </svg>
      </div>
    </div>

    <aside class="scenario-controls" aria-label="V与V预警验证参数">
      <div class="scenario-control-head">
        <div><span>规则实验台</span><strong>弱异常验证</strong></div>
        <el-icon><Bell /></el-icon>
      </div>
      <div class="preset-row">
        <el-button size="small" @click="applyPreset('normal')">正常波动</el-button>
        <el-button size="small" @click="applyPreset('weak')">弱异常</el-button>
        <el-button size="small" @click="applyPreset('hard')">越过阈值</el-button>
      </div>
      <el-segmented v-model="mode" :options="[
        { label: '单一硬阈值', value: 'single' },
        { label: '多维规则', value: 'multi' },
      ]" />
      <label class="scenario-range">
        <span>轨道电路电压 <b>{{ voltage.toFixed(2) }}V</b></span>
        <el-slider v-model="voltage" :min="0.5" :max="2.2" :step="0.05" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>正常基线 <b>{{ baseline.toFixed(2) }}V</b></span>
        <el-slider v-model="baseline" :min="1.6" :max="2.2" :step="0.05" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>异常持续时间 <b>{{ duration }}小时</b></span>
        <el-slider v-model="duration" :max="24" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>信号噪声 <b>{{ noise }}%</b></span>
        <el-slider v-model="noise" :max="30" :show-tooltip="false" />
      </label>
      <label v-if="mode === 'single'" class="scenario-range">
        <span>硬阈值 <b>{{ hardThreshold.toFixed(2) }}V</b></span>
        <el-slider v-model="hardThreshold" :min="0.6" :max="1.2" :step="0.02" :show-tooltip="false" />
      </label>
      <label v-else class="scenario-range">
        <span>至少满足条件 <b>{{ requiredRules }}项</b></span>
        <el-slider v-model="requiredRules" :min="1" :max="3" :step="1" :show-tooltip="false" />
      </label>
      <el-switch v-model="adjacent" active-text="邻区存在关联异常" inactive-text="邻区无关联异常" />
      <label class="scenario-range">
        <span>列车接近进度 <b>{{ progress }}%</b></span>
        <el-slider v-model="progress" :show-tooltip="false" />
      </label>
    </aside>

    <div class="criteria-lane">
      <div v-for="criterion in criteria" :key="criterion.id" :class="{ met: criterion.met }">
        <el-icon><Select v-if="criterion.met" /><CircleClose v-else /></el-icon>
        <span>{{ criterion.label }}</span>
      </div>
    </div>

    <div class="scenario-feedback" :class="`feedback-${resultType.level}`" aria-live="polite">
      <div>
        <span>{{ mode === 'single' ? '硬阈值验证结果' : '多维规则验证结果' }}</span>
        <strong>{{ resultType.title }}</strong>
      </div>
      <div class="feedback-outcome">
        <span>信号可信度 {{ signalQuality }}%</span>
        <p>{{ resultType.detail }}</p>
      </div>
    </div>
  </div>
</template>

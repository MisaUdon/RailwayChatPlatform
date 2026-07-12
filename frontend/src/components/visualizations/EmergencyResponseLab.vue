<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { Refresh, VideoPause, VideoPlay } from '@element-plus/icons-vue'

import type { TechVisualization } from '@/data/content'
import RailScenarioCanvas from './RailScenarioCanvas.vue'

defineProps<{ visualization: TechVisualization }>()

const trainASpeed = ref(250)
const trainBSpeed = ref(220)
const initialDistance = ref(2200)
const detectionDelay = ref(1.8)
const transmissionDelay = ref(1.4)
const atpDelay = ref(0.8)
const deceleration = ref(1.05)
const autoProtect = ref(true)
const progress = ref(0)
const playing = ref(false)
let timer: ReturnType<typeof setInterval> | undefined

const responseDelay = computed(() => detectionDelay.value + (autoProtect.value ? 0.35 : transmissionDelay.value) + atpDelay.value)
const speedBms = computed(() => trainBSpeed.value / 3.6)
const travelledBeforeBrake = computed(() => speedBms.value * responseDelay.value)
const brakingDistance = computed(() => (speedBms.value ** 2) / (2 * deceleration.value))
const intrusionAllowance = computed(() => (trainASpeed.value / 3.6) * Math.min(detectionDelay.value, 3) * 0.22)
const totalRequired = computed(() => travelledBeforeBrake.value + brakingDistance.value + intrusionAllowance.value)
const remainingDistance = computed(() => Math.round(initialDistance.value - totalRequired.value))
const safe = computed(() => remainingDistance.value > 45)
const eventSecond = computed(() => (progress.value / 100) * 9)

const events = computed(() => [
  { time: 0, label: '异常发生', reached: eventSecond.value >= 0 },
  { time: detectionDelay.value, label: '系统识别', reached: eventSecond.value >= detectionDelay.value },
  { time: detectionDelay.value + (autoProtect.value ? 0.35 : transmissionDelay.value), label: autoProtect.value ? '自动邻线保护' : '调度信息传递', reached: eventSecond.value >= detectionDelay.value + (autoProtect.value ? 0.35 : transmissionDelay.value) },
  { time: responseDelay.value, label: 'ATP执行制动', reached: eventSecond.value >= responseDelay.value },
  { time: 9, label: safe.value ? '保持安全间隔' : '风险窗口耗尽', reached: eventSecond.value >= 9 },
])

const currentEvent = computed(() => {
  const reached = events.value.filter((event) => event.reached)
  return reached[reached.length - 1] ?? events.value[0]
})
const sceneState = computed(() => ({
  progress: progress.value,
  safe: safe.value,
  autoProtect: autoProtect.value,
  trainASpeed: trainASpeed.value,
  trainBSpeed: trainBSpeed.value,
  responseDelay: responseDelay.value,
}))

const stop = () => {
  playing.value = false
  if (timer) clearInterval(timer)
  timer = undefined
}
const play = () => {
  if (progress.value >= 100) progress.value = 0
  stop()
  playing.value = true
  timer = setInterval(() => {
    progress.value += 1
    if (progress.value >= 100) stop()
  }, 70)
}
const reset = () => {
  stop()
  progress.value = 0
}
const applyPreset = (preset: 'manual' | 'automatic') => {
  reset()
  if (preset === 'manual') {
    detectionDelay.value = 2.4; transmissionDelay.value = 3.2; atpDelay.value = 1.1; autoProtect.value = false
  } else {
    detectionDelay.value = 1.1; transmissionDelay.value = 0.6; atpDelay.value = 0.5; autoProtect.value = true
  }
}
onUnmounted(stop)
</script>

<template>
  <div class="scenario-lab emergency-scenario">
    <div class="scenario-stage">
      <RailScenarioCanvas mode="emergency" :state="sceneState" label="双线铁路应急联动时序虚拟场景" />
      <div class="scene-hud scene-hud-top">
        <span>推演时间</span>
        <strong>{{ eventSecond.toFixed(1) }}s / 9s</strong>
      </div>
      <div class="emergency-distance" :class="{ danger: !safe }">
        <span>预计剩余间隔</span>
        <strong>{{ remainingDistance }} m</strong>
      </div>
    </div>

    <aside class="scenario-controls" aria-label="应急联动情景参数">
      <div class="scenario-control-head">
        <div><span>时序参数</span><strong>邻线联动推演</strong></div>
        <strong class="response-time">{{ responseDelay.toFixed(1) }}s</strong>
      </div>
      <div class="preset-row">
        <el-button size="small" @click="applyPreset('manual')">人工传递</el-button>
        <el-button size="small" @click="applyPreset('automatic')">自动联动</el-button>
      </div>
      <div class="player-row">
        <el-button v-if="!playing" type="primary" :icon="VideoPlay" @click="play">开始推演</el-button>
        <el-button v-else :icon="VideoPause" @click="stop">暂停</el-button>
        <el-button :icon="Refresh" circle aria-label="重置推演" @click="reset" />
      </div>
      <label class="scenario-range">
        <span>异常列车速度 <b>{{ trainASpeed }}km/h</b></span>
        <el-slider v-model="trainASpeed" :min="120" :max="300" :step="10" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>邻线列车速度 <b>{{ trainBSpeed }}km/h</b></span>
        <el-slider v-model="trainBSpeed" :min="100" :max="300" :step="10" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>初始间距 <b>{{ initialDistance }}m</b></span>
        <el-slider v-model="initialDistance" :min="800" :max="3500" :step="100" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>异常识别延迟 <b>{{ detectionDelay.toFixed(1) }}s</b></span>
        <el-slider v-model="detectionDelay" :min="0.5" :max="4" :step="0.1" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>信息传递延迟 <b>{{ transmissionDelay.toFixed(1) }}s</b></span>
        <el-slider v-model="transmissionDelay" :min="0.2" :max="5" :step="0.1" :disabled="autoProtect" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>ATP响应时间 <b>{{ atpDelay.toFixed(1) }}s</b></span>
        <el-slider v-model="atpDelay" :min="0.2" :max="2" :step="0.1" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>制动减速度 <b>{{ deceleration.toFixed(2) }}m/s²</b></span>
        <el-slider v-model="deceleration" :min="0.6" :max="1.5" :step="0.05" :show-tooltip="false" />
      </label>
      <el-switch v-model="autoProtect" active-text="启用自动邻线保护" inactive-text="采用人工信息传递" />
    </aside>

    <div class="emergency-lanes" role="list" aria-label="应急响应时间线">
      <div v-for="event in events" :key="event.label" :class="{ reached: event.reached }">
        <span>{{ event.time.toFixed(1) }}s</span>
        <strong>{{ event.label }}</strong>
      </div>
      <i :style="{ width: `${progress}%` }"></i>
    </div>

    <div class="scenario-feedback" :class="safe ? 'feedback-normal' : 'feedback-danger'" aria-live="polite">
      <div>
        <span>当前节点</span>
        <strong>{{ currentEvent.label }}</strong>
      </div>
      <div class="feedback-outcome">
        <span>{{ safe ? '可形成保护窗口' : '响应窗口不足' }}</span>
        <p>响应链耗时 {{ responseDelay.toFixed(1) }} 秒，预计制动距离 {{ Math.round(totalRequired) }} 米。自动联动时间为机制示意。</p>
      </div>
    </div>
  </div>
</template>

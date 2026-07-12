<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { Refresh, VideoPause, VideoPlay } from '@element-plus/icons-vue'

import type { TechVisualization } from '@/data/content'
import RailScenarioCanvas from './RailScenarioCanvas.vue'

defineProps<{ visualization: TechVisualization }>()

const progress = ref(38)
const frequency = ref(65)
const axleLoad = ref(52)
const inspectionGap = ref(45)
const sensorNoise = ref(18)
const maintenanceLine = ref(48)
const selectedSources = ref(['ultrasound', 'vibration', 'history'])
const decision = ref<'observe' | 'inspect' | 'limit' | 'repair'>('inspect')
const playing = ref(false)
let timer: ReturnType<typeof setInterval> | undefined

const sources = [
  { id: 'ultrasound', label: '超声' },
  { id: 'vibration', label: '振动' },
  { id: 'voltage', label: '电压' },
  { id: 'history', label: '履历' },
]

const damage = computed(() => Math.min(94, Math.round(
  8 + progress.value * (0.24 + frequency.value / 420 + axleLoad.value / 520),
)))
const confidence = computed(() => Math.max(26, Math.round(
  42 + selectedSources.value.length * 14 - sensorNoise.value * 0.32 - inspectionGap.value * 0.16,
)))
const health = computed(() => Math.max(8, Math.round(100 - damage.value * 0.82)))
const recommended = computed(() => health.value <= maintenanceLine.value ? 'repair' : health.value <= maintenanceLine.value + 14 ? 'inspect' : 'observe')

const outcome = computed(() => {
  if (confidence.value < 48) return { level: 'warning', title: '趋势可信度不足', detail: '检测间隔或噪声过大，需要补充数据后再作维护决策。' }
  if (decision.value === 'repair' && health.value > maintenanceLine.value + 22) return { level: 'warning', title: '维护时机偏早', detail: '风险较低，立即维修会增加不必要的停运成本。' }
  if ((decision.value === 'observe' || decision.value === 'inspect') && health.value <= maintenanceLine.value) return { level: 'danger', title: '错过维护窗口', detail: '健康度已越过触发线，应升级为限速复核或安排维修。' }
  if (decision.value === recommended.value || (decision.value === 'limit' && health.value <= maintenanceLine.value + 8)) return { level: 'normal', title: '决策与趋势匹配', detail: '当前处置兼顾风险暴露时间和维护成本。' }
  return { level: 'warning', title: '继续观察变化', detail: '当前方案可以执行，但需要缩短下一次检测间隔。' }
})

const sceneState = computed(() => ({
  progress: progress.value,
  health: health.value,
  damage: damage.value,
  sourceCount: selectedSources.value.length,
  confidence: confidence.value,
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
  }, 90)
}
const reset = () => {
  stop()
  progress.value = 38
  decision.value = 'inspect'
}
onUnmounted(stop)
</script>

<template>
  <div class="scenario-lab phm-scenario">
    <div class="scenario-stage">
      <RailScenarioCanvas mode="phm" :state="sceneState" label="PHM健康退化与维修决策虚拟铁路场景" />
      <div class="scene-hud scene-hud-top">
        <span>累计运行 {{ progress }}%</span>
        <strong>健康度 {{ health }}</strong>
      </div>
      <div class="phm-gauge" :style="{ '--health': `${health}%` }">
        <span>趋势可信度</span>
        <strong>{{ confidence }}%</strong>
      </div>
    </div>

    <aside class="scenario-controls" aria-label="PHM情景参数">
      <div class="scenario-control-head">
        <div><span>情景参数</span><strong>健康退化实验</strong></div>
        <strong class="health-number">{{ health }}</strong>
      </div>
      <div class="player-row">
        <el-button v-if="!playing" type="primary" :icon="VideoPlay" @click="play">运行</el-button>
        <el-button v-else :icon="VideoPause" @click="stop">暂停</el-button>
        <el-button :icon="Refresh" circle aria-label="重置推演" @click="reset" />
      </div>
      <label class="scenario-range">
        <span>风险演化进度 <b>{{ progress }}%</b></span>
        <el-slider v-model="progress" :show-tooltip="false" @input="stop" />
      </label>
      <label class="scenario-range">
        <span>列车通过频率 <b>{{ frequency }}%</b></span>
        <el-slider v-model="frequency" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>平均轴重水平 <b>{{ axleLoad }}%</b></span>
        <el-slider v-model="axleLoad" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>检测间隔 <b>{{ inspectionGap }}%</b></span>
        <el-slider v-model="inspectionGap" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>传感器噪声 <b>{{ sensorNoise }}%</b></span>
        <el-slider v-model="sensorNoise" :show-tooltip="false" />
      </label>
      <label class="scenario-range">
        <span>维修触发线 <b>{{ maintenanceLine }}</b></span>
        <el-slider v-model="maintenanceLine" :min="30" :max="70" :show-tooltip="false" />
      </label>
      <el-checkbox-group v-model="selectedSources" class="compact-checks" aria-label="PHM数据源">
        <el-checkbox-button v-for="source in sources" :key="source.id" :value="source.id">{{ source.label }}</el-checkbox-button>
      </el-checkbox-group>
    </aside>

    <div class="decision-track" aria-label="选择维护决策">
      <button v-for="item in [
        { value: 'observe', label: '继续观察' },
        { value: 'inspect', label: '安排复检' },
        { value: 'limit', label: '限速运行' },
        { value: 'repair', label: '立即维修' },
      ]" :key="item.value" type="button" :class="{ active: decision === item.value }" @click="decision = item.value as typeof decision">
        {{ item.label }}
      </button>
    </div>

    <div class="scenario-feedback" :class="`feedback-${outcome.level}`" aria-live="polite">
      <div>
        <span>当前损伤 {{ damage }}%</span>
        <strong>{{ outcome.title }}</strong>
      </div>
      <div class="feedback-outcome">
        <span>PHM判断</span>
        <p>{{ outcome.detail }}</p>
      </div>
    </div>
  </div>
</template>

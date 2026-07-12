<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as THREE from 'three'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js'

type SceneMode = 'twin' | 'phm' | 'warning' | 'emergency'

const props = defineProps<{
  mode: SceneMode
  state: Record<string, number | boolean | string>
  label: string
}>()

const host = ref<HTMLDivElement>()
const canvas = ref<HTMLCanvasElement>()
const supported = ref(true)

let renderer: THREE.WebGLRenderer | undefined
let scene: THREE.Scene | undefined
let camera: THREE.PerspectiveCamera | undefined
let controls: OrbitControls | undefined
let observer: ResizeObserver | undefined
let frame = 0
const refs = new Map<string, THREE.Object3D>()
const materials = new Map<string, THREE.MeshStandardMaterial>()

const palette = {
  rail: 0x59636a,
  sleeper: 0x786f65,
  ballast: 0xc8cbc7,
  ground: 0xdde4df,
  green: 0x2c695d,
  greenSoft: 0x75a79c,
  amber: 0xd39a3f,
  red: 0xc4533d,
  blue: 0x39788a,
  dark: 0x243138,
  white: 0xf6f8f7,
}

const material = (name: string, color: number, options: THREE.MeshStandardMaterialParameters = {}) => {
  const value = new THREE.MeshStandardMaterial({ color, roughness: 0.72, metalness: 0.08, ...options })
  materials.set(name, value)
  return value
}

const box = (
  parent: THREE.Object3D,
  name: string,
  size: [number, number, number],
  position: [number, number, number],
  color: number,
  options: THREE.MeshStandardMaterialParameters = {},
) => {
  const mesh = new THREE.Mesh(new THREE.BoxGeometry(...size), material(`${name}-material`, color, options))
  mesh.name = name
  mesh.position.set(...position)
  mesh.castShadow = true
  mesh.receiveShadow = true
  parent.add(mesh)
  refs.set(name, mesh)
  return mesh
}

const cylinder = (
  parent: THREE.Object3D,
  name: string,
  radius: number,
  height: number,
  position: [number, number, number],
  color: number,
) => {
  const mesh = new THREE.Mesh(
    new THREE.CylinderGeometry(radius, radius, height, 18),
    material(`${name}-material`, color),
  )
  mesh.name = name
  mesh.position.set(...position)
  mesh.castShadow = true
  parent.add(mesh)
  refs.set(name, mesh)
  return mesh
}

const addTrack = (parent: THREE.Object3D, z = 0, length = 12, prefix = 'track') => {
  box(parent, `${prefix}-ballast`, [length, 0.18, 2.45], [0, 0.05, z], palette.ballast)
  for (let x = -length / 2 + 0.35, index = 0; x < length / 2; x += 0.58, index += 1) {
    box(parent, `${prefix}-sleeper-${index}`, [0.18, 0.16, 2.1], [x, 0.22, z], palette.sleeper)
  }
  box(parent, `${prefix}-rail-a`, [length, 0.16, 0.12], [0, 0.39, z - 0.68], palette.rail, { metalness: 0.45 })
  box(parent, `${prefix}-rail-b`, [length, 0.16, 0.12], [0, 0.39, z + 0.68], palette.rail, { metalness: 0.45 })
}

const addTrain = (parent: THREE.Object3D, name: string, z: number, color: number) => {
  const group = new THREE.Group()
  group.name = name
  box(group, `${name}-body`, [2.35, 0.62, 1.08], [0, 0.98, 0], color, { roughness: 0.42 })
  const nose = box(group, `${name}-nose`, [0.72, 0.48, 1], [1.42, 0.92, 0], color)
  nose.rotation.z = -0.12
  box(group, `${name}-window`, [0.58, 0.2, 1.09], [0.66, 1.1, 0], palette.dark)
  for (const wheelX of [-0.72, 0.72]) {
    for (const wheelZ of [-0.47, 0.47]) {
      const wheel = cylinder(group, `${name}-wheel-${wheelX}-${wheelZ}`, 0.15, 0.1, [wheelX, 0.61, wheelZ], palette.dark)
      wheel.rotation.x = Math.PI / 2
    }
  }
  group.position.z = z
  parent.add(group)
  refs.set(name, group)
  return group
}

const addSignal = (parent: THREE.Object3D, name: string, x: number, z: number) => {
  cylinder(parent, `${name}-mast`, 0.055, 1.7, [x, 1.12, z], palette.dark)
  box(parent, `${name}-head`, [0.28, 0.68, 0.25], [x, 1.9, z], palette.dark)
  const red = new THREE.Mesh(
    new THREE.SphereGeometry(0.105, 18, 18),
    material(`${name}-red-material`, palette.red, { emissive: palette.red, emissiveIntensity: 0.2 }),
  )
  red.position.set(x - 0.15, 2.04, z)
  red.rotation.y = Math.PI / 2
  parent.add(red)
  refs.set(`${name}-red`, red)
  const green = red.clone()
  green.material = material(`${name}-green-material`, palette.green, { emissive: palette.green, emissiveIntensity: 1.4 })
  green.position.y = 1.77
  parent.add(green)
  refs.set(`${name}-green`, green)
}

const addDataLink = (parent: THREE.Object3D, name: string, from: THREE.Vector3, to: THREE.Vector3, color: number) => {
  const direction = new THREE.Vector3().subVectors(to, from)
  const mesh = new THREE.Mesh(
    new THREE.CylinderGeometry(0.025, 0.025, direction.length(), 8),
    material(`${name}-material`, color, { emissive: color, emissiveIntensity: 0.35 }),
  )
  mesh.position.copy(from).add(to).multiplyScalar(0.5)
  mesh.quaternion.setFromUnitVectors(new THREE.Vector3(0, 1, 0), direction.clone().normalize())
  parent.add(mesh)
  refs.set(name, mesh)
  return mesh
}

const buildTwinScene = (root: THREE.Group) => {
  addTrack(root, 0, 12, 'twin-track')
  addTrain(root, 'twin-inspection-train', 0, palette.green)
  refs.get('twin-inspection-train')!.position.x = -3.9
  box(root, 'twin-defect', [0.18, 0.24, 0.28], [0.3, 0.56, -0.68], palette.red, { emissive: palette.red, emissiveIntensity: 0.7 })

  const hub = cylinder(root, 'twin-hub', 0.32, 0.18, [3.7, 1.85, -2.2], palette.green)
  hub.rotation.x = Math.PI / 2
  const nodePositions: [number, number, number][] = [[-2.8, 1.25, -2.2], [-1.1, 1.5, -2.2], [0.8, 1.35, -2.2], [2.45, 1.55, -2.2]]
  nodePositions.forEach((position, index) => {
    const node = box(root, `twin-node-${index}`, [0.85, 0.34, 0.5], position, palette.greenSoft)
    addDataLink(root, `twin-link-${index}`, node.position, index === nodePositions.length - 1 ? hub.position : new THREE.Vector3(...nodePositions[index + 1]), palette.green)
  })
  addDataLink(root, 'twin-defect-link', new THREE.Vector3(0.3, 0.75, -0.68), new THREE.Vector3(0.8, 1.2, -2.2), palette.red)
}

const buildPhmScene = (root: THREE.Group) => {
  addTrack(root, 0, 12, 'phm-track')
  addTrain(root, 'phm-train', 0, palette.blue)
  box(root, 'phm-defect', [0.12, 0.2, 0.18], [0, 0.55, -0.68], palette.red, { emissive: palette.red, emissiveIntensity: 0.8 })
  for (const [index, x] of [-3.2, -0.8, 1.8, 4].entries()) {
    cylinder(root, `phm-sensor-${index}`, 0.11, 0.42, [x, 0.72, 1.45], palette.green)
    addDataLink(root, `phm-sensor-link-${index}`, new THREE.Vector3(x, 0.95, 1.45), new THREE.Vector3(4.7, 2, 2.35), palette.greenSoft)
  }
  box(root, 'phm-monitor', [1.3, 1.25, 0.18], [4.7, 1.75, 2.35], palette.dark)
  box(root, 'phm-health-fill', [0.16, 0.8, 0.07], [4.7, 1.72, 2.24], palette.green, { emissive: palette.green, emissiveIntensity: 0.5 })
}

const buildWarningScene = (root: THREE.Group) => {
  addTrack(root, 0, 12, 'warning-track')
  addTrain(root, 'warning-train', 0, palette.blue)
  addSignal(root, 'warning-signal', 1.55, -1.35)
  box(root, 'warning-cabinet', [1.1, 1.25, 0.8], [3.9, 0.82, 1.8], palette.white)
  for (const [index, x] of [-2.8, 0, 2.8].entries()) {
    cylinder(root, `warning-node-${index}`, 0.12, 0.36, [x, 0.68, 1.25], palette.green)
    addDataLink(root, `warning-link-${index}`, new THREE.Vector3(x, 0.9, 1.25), new THREE.Vector3(3.9, 1.1, 1.8), palette.greenSoft)
  }
  box(root, 'warning-risk-zone', [2.2, 0.025, 2.05], [0.3, 0.51, 0], palette.red, { transparent: true, opacity: 0.26 })
}

const buildEmergencyScene = (root: THREE.Group) => {
  addTrack(root, -1.45, 13, 'emergency-track-a')
  addTrack(root, 1.45, 13, 'emergency-track-b')
  const trainA = addTrain(root, 'emergency-train-a', -1.45, palette.green)
  const trainB = addTrain(root, 'emergency-train-b', 1.45, palette.blue)
  trainB.rotation.y = Math.PI
  addSignal(root, 'emergency-signal-a', 1.2, -2.65)
  addSignal(root, 'emergency-signal-b', 1.2, 2.65)
  box(root, 'emergency-risk-zone', [1.4, 0.035, 4.5], [0, 0.5, 0], palette.red, { transparent: true, opacity: 0.22 })
  const center = new THREE.Vector3(0, 2.7, 0)
  addDataLink(root, 'emergency-command-a', center, new THREE.Vector3(1.2, 2.05, -2.65), palette.amber)
  addDataLink(root, 'emergency-command-b', center, new THREE.Vector3(1.2, 2.05, 2.65), palette.amber)
  cylinder(root, 'emergency-control', 0.38, 0.2, [0, 2.7, 0], palette.amber).rotation.x = Math.PI / 2
  trainA.position.x = -4.2
  trainB.position.x = 4.2
}

const setMaterialColor = (name: string, color: number, emissiveIntensity = 0) => {
  const value = materials.get(name)
  if (!value) return
  value.color.setHex(color)
  value.emissive.setHex(emissiveIntensity ? color : 0x000000)
  value.emissiveIntensity = emissiveIntensity
}

const updateTwin = () => {
  const severity = Number(props.state.severity ?? 40)
  const completeness = Number(props.state.completeness ?? 75)
  const inspectionCoverage = Number(props.state.inspectionCoverage ?? 68)
  const sensorOnline = Number(props.state.sensorOnline ?? 75)
  const location = Number(props.state.location ?? 50)
  const activeStage = Number(props.state.activeStage ?? 0)
  const defect = refs.get('twin-defect')
  if (defect) {
    defect.position.x = -3.7 + location * 0.074
    defect.scale.setScalar(0.65 + severity / 65)
  }
  const activeLayers = [completeness >= 25, completeness >= 65, inspectionCoverage >= 55, sensorOnline >= 55]
  for (let index = 0; index < 4; index += 1) {
    const active = activeLayers[index]
    setMaterialColor(`twin-node-${index}-material`, active ? palette.green : 0x9aa39f, active ? 0.3 : 0)
    setMaterialColor(`twin-link-${index}-material`, active ? palette.green : 0xaeb6b2, active ? 0.35 : 0)
    const node = refs.get(`twin-node-${index}`)
    if (node) node.scale.setScalar(index === Math.min(activeStage, 3) ? 1.13 : 1)
  }
}

const updatePhm = () => {
  const progress = Number(props.state.progress ?? 0)
  const health = Number(props.state.health ?? 100)
  const damage = Number(props.state.damage ?? 0)
  const sourceCount = Number(props.state.sourceCount ?? 3)
  const train = refs.get('phm-train')
  if (train) train.position.x = -5.1 + progress * 0.102
  const defect = refs.get('phm-defect')
  if (defect) defect.scale.set(1 + damage / 45, 1 + damage / 28, 1 + damage / 50)
  const fill = refs.get('phm-health-fill')
  if (fill) {
    fill.scale.y = Math.max(0.08, health / 100)
    fill.position.y = 1.32 + (0.8 * Math.max(0.08, health / 100)) / 2
  }
  setMaterialColor('phm-health-fill-material', health < 45 ? palette.red : health < 65 ? palette.amber : palette.green, 0.4)
  for (let index = 0; index < 4; index += 1) {
    const active = index < sourceCount
    setMaterialColor(`phm-sensor-${index}-material`, active ? palette.green : 0x9aa39f, active ? 0.35 : 0)
    const link = refs.get(`phm-sensor-link-${index}`)
    if (link) link.visible = active
  }
}

const setSignal = (prefix: string, alert: boolean) => {
  const red = materials.get(`${prefix}-red-material`)
  const green = materials.get(`${prefix}-green-material`)
  if (red && green) {
    red.emissiveIntensity = alert ? 2.4 : 0.12
    green.emissiveIntensity = alert ? 0.12 : 2.1
  }
}

const updateWarning = () => {
  const progress = Number(props.state.progress ?? 30)
  const alert = Boolean(props.state.alert)
  const voltage = Number(props.state.voltage ?? 1.5)
  const train = refs.get('warning-train')
  if (train) train.position.x = -5 + progress * 0.073
  const risk = refs.get('warning-risk-zone')
  if (risk) risk.visible = voltage < 1.8
  setSignal('warning-signal', alert)
  for (let index = 0; index < 3; index += 1) {
    const active = Boolean(props.state.adjacent) || index === 1
    setMaterialColor(`warning-node-${index}-material`, active ? palette.amber : palette.green, active ? 0.45 : 0.15)
  }
}

const updateEmergency = () => {
  const progress = Number(props.state.progress ?? 0)
  const safe = Boolean(props.state.safe)
  const autoProtect = Boolean(props.state.autoProtect)
  const speedA = Number(props.state.trainASpeed ?? 250) / 250
  const speedB = Number(props.state.trainBSpeed ?? 220) / 220
  const responseDelay = Number(props.state.responseDelay ?? 3)
  const trainA = refs.get('emergency-train-a')
  const trainB = refs.get('emergency-train-b')
  if (trainA) trainA.position.x = -4.7 + Math.min(progress, 78) * 0.045 * speedA
  if (trainB) trainB.position.x = 4.7 - progress * (safe ? 0.035 : 0.052) * speedB
  const risk = refs.get('emergency-risk-zone')
  if (risk) risk.scale.x = safe ? 0.65 + responseDelay * 0.06 : 1.1 + responseDelay * 0.08
  setSignal('emergency-signal-a', progress > 22)
  setSignal('emergency-signal-b', autoProtect && progress > 28)
  setMaterialColor('emergency-command-a-material', progress > 18 ? palette.amber : 0x9aa39f, progress > 18 ? 0.55 : 0)
  setMaterialColor('emergency-command-b-material', autoProtect && progress > 28 ? palette.amber : 0x9aa39f, autoProtect && progress > 28 ? 0.55 : 0)
}

const updateScene = () => {
  if (props.mode === 'twin') updateTwin()
  if (props.mode === 'phm') updatePhm()
  if (props.mode === 'warning') updateWarning()
  if (props.mode === 'emergency') updateEmergency()
  renderer?.render(scene!, camera!)
}

const resize = () => {
  if (!host.value || !renderer || !camera) return
  const width = host.value.clientWidth
  const height = host.value.clientHeight
  renderer.setSize(width, height, false)
  camera.aspect = width / height
  camera.updateProjectionMatrix()
  renderer.render(scene!, camera)
}

onMounted(() => {
  if (!canvas.value || !host.value) return
  try {
    renderer = new THREE.WebGLRenderer({ canvas: canvas.value, antialias: true, alpha: false, powerPreference: 'high-performance' })
  } catch {
    supported.value = false
    return
  }
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 1.5))
  renderer.shadowMap.enabled = window.innerWidth > 760
  renderer.shadowMap.type = THREE.PCFSoftShadowMap
  renderer.outputColorSpace = THREE.SRGBColorSpace
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 1.05

  scene = new THREE.Scene()
  scene.background = new THREE.Color(0xe7ece9)
  scene.fog = new THREE.Fog(0xe7ece9, 12, 24)
  camera = new THREE.PerspectiveCamera(38, 1, 0.1, 60)
  camera.position.set(props.mode === 'emergency' ? 8.2 : 7.6, 6.3, props.mode === 'emergency' ? 9.8 : 8.2)
  camera.lookAt(0, 0.5, 0)

  scene.add(new THREE.HemisphereLight(0xffffff, 0x809089, 1.9))
  const sunlight = new THREE.DirectionalLight(0xffffff, 2.6)
  sunlight.position.set(-4, 9, 5)
  sunlight.castShadow = true
  sunlight.shadow.mapSize.set(1024, 1024)
  sunlight.shadow.camera.left = -8
  sunlight.shadow.camera.right = 8
  sunlight.shadow.camera.top = 8
  sunlight.shadow.camera.bottom = -8
  scene.add(sunlight)

  const root = new THREE.Group()
  scene.add(root)
  box(root, 'scene-ground', [18, 0.22, 12], [0, -0.18, 0], palette.ground)
  if (props.mode === 'twin') buildTwinScene(root)
  if (props.mode === 'phm') buildPhmScene(root)
  if (props.mode === 'warning') buildWarningScene(root)
  if (props.mode === 'emergency') buildEmergencyScene(root)

  controls = new OrbitControls(camera, renderer.domElement)
  controls.enablePan = false
  controls.enableDamping = true
  controls.dampingFactor = 0.08
  controls.minDistance = 7
  controls.maxDistance = 18
  controls.maxPolarAngle = Math.PI * 0.46
  controls.target.set(0, 0.6, 0)
  controls.addEventListener('change', updateScene)
  observer = new ResizeObserver(resize)
  observer.observe(host.value)
  resize()
  updateScene()
})

watch(() => props.state, updateScene, { deep: true })

onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  observer?.disconnect()
  controls?.dispose()
  scene?.traverse((object) => {
    if (object instanceof THREE.Mesh) object.geometry.dispose()
  })
  materials.forEach((value) => value.dispose())
  renderer?.dispose()
})
</script>

<template>
  <div ref="host" class="rail-scene" role="img" :aria-label="label">
    <canvas v-show="supported" ref="canvas"></canvas>
    <div v-if="!supported" class="rail-scene-fallback">
      当前浏览器无法启动三维场景，请使用参数面板查看模拟结果。
    </div>
    <div class="rail-scene-corner" aria-hidden="true">
      <span>虚拟铁路场景</span>
      <small>拖动旋转 · 滚轮缩放</small>
    </div>
  </div>
</template>

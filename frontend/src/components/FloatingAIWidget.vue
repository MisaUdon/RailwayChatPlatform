<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ChatDotRound, Close, Delete, Document, Microphone, Promotion, UploadFilled } from '@element-plus/icons-vue'

import { sendChatMessage, type AudioTranscript, type ChatMessage } from '@/api/chat'
import { renderMarkdown } from '@/utils/markdown'
import { captureCurrentPageContext, shouldUseCurrentPage } from '@/utils/pageContext'
import { createSpeechTranscriber, type SpeechTranscriber } from '@/utils/speechRecognition'

interface UIMessage extends ChatMessage {
  pending?: boolean
}

const open = ref(false)
const route = useRoute()
const provider = ref('qwen')
const sessionId = ref('')
const message = ref('')
const floatingFileInput = ref<HTMLInputElement>()
const files = ref<File[]>([])
const sending = ref(false)
const recording = ref(false)
const hintVisible = ref(false)
const mediaRecorder = ref<MediaRecorder>()
const speechTranscriber = ref<SpeechTranscriber>()
const audioChunks = ref<Blob[]>([])
const audioTranscripts = ref<AudioTranscript[]>([])
let hintTimer: number | undefined
const messages = ref<UIMessage[]>([
  {
    id: 'floating-welcome',
    session_id: '',
    role: 'assistant',
    provider: 'qwen',
    content: '你好，我是高铁事故信息化分析与科普智能体，请问有什么可以帮到您？',
    created_at: new Date().toISOString(),
  },
])

const canSend = computed(() => Boolean(message.value.trim() || files.value.length) && !sending.value)
const openFilePicker = () => floatingFileInput.value?.click()

const hideHint = () => {
  if (hintTimer) window.clearTimeout(hintTimer)
  hintTimer = undefined
  hintVisible.value = false
}

const showHint = () => {
  if (open.value) return
  if (hintTimer) window.clearTimeout(hintTimer)
  hintVisible.value = true
  hintTimer = window.setTimeout(() => {
    hintVisible.value = false
    hintTimer = undefined
  }, 2600)
}

onMounted(showHint)
onBeforeUnmount(hideHint)

watch(
  () => route.fullPath,
  () => showHint(),
)

watch(open, (value) => {
  if (value) hideHint()
})

const onFileChange = (event: Event) => {
  const input = event.target as HTMLInputElement
  files.value.push(...Array.from(input.files ?? []))
  audioTranscripts.value = audioTranscripts.value.filter((item) =>
    files.value.some((file) => file.name === item.name),
  )
  input.value = ''
}

const removeFile = (index: number) => {
  const removed = files.value[index]
  files.value.splice(index, 1)
  if (removed) {
    audioTranscripts.value = audioTranscripts.value.filter((item) => item.name !== removed.name)
  }
}

const startRecording = async () => {
  if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
    ElMessage.warning('当前浏览器不支持录音')
    return
  }

  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    audioChunks.value = []
    speechTranscriber.value = createSpeechTranscriber()
    const recorder = new MediaRecorder(stream)
    recorder.ondataavailable = (event) => {
      if (event.data.size > 0) audioChunks.value.push(event.data)
    }
    recorder.onstop = () => {
      stream.getTracks().forEach((track) => track.stop())
      const blob = new Blob(audioChunks.value, { type: recorder.mimeType || 'audio/webm' })
      const file = new File([blob], `voice-${Date.now()}.webm`, { type: blob.type || 'audio/webm' })
      files.value.push(file)
      const transcript = speechTranscriber.value?.text()
      if (transcript) {
        audioTranscripts.value.push({ name: file.name, text: transcript })
      }
      speechTranscriber.value = undefined
      recording.value = false
      ElMessage.success('语音已添加为附件')
    }
    mediaRecorder.value = recorder
    recorder.start()
    speechTranscriber.value?.start()
    recording.value = true
  } catch {
    ElMessage.error('无法访问麦克风，请检查浏览器权限')
  }
}

const stopRecording = () => {
  speechTranscriber.value?.stop()
  if (mediaRecorder.value?.state === 'recording') {
    mediaRecorder.value.stop()
  }
}

const send = async () => {
  if (!message.value.trim() && files.value.length === 0) {
    ElMessage.warning('请输入问题或录制')
    return
  }

  const currentPage = shouldUseCurrentPage(message.value) ? captureCurrentPageContext() : undefined
  const tempUser: UIMessage = {
    id: `floating_user_${Date.now()}`,
    session_id: sessionId.value,
    role: 'user',
    provider: provider.value,
    content: message.value || '（仅上传附件）',
    created_at: new Date().toISOString(),
  }
  const tempAssistant: UIMessage = {
    id: `floating_assistant_${Date.now()}`,
    session_id: sessionId.value,
    role: 'assistant',
    provider: provider.value,
    content: '正在分析……',
    created_at: new Date().toISOString(),
    pending: true,
  }
  messages.value.push(tempUser, tempAssistant)

  const currentMessage = message.value
  const currentFiles = [...files.value]
  const currentAudioTranscripts = audioTranscripts.value.filter((item) =>
    currentFiles.some((file) => file.name === item.name),
  )
  message.value = ''
  files.value = []
  audioTranscripts.value = []
  sending.value = true

  await nextTick()
  document.querySelector('.floating-ai-messages')?.scrollTo({ top: 999999, behavior: 'smooth' })

  try {
    const response = await sendChatMessage({
      sessionId: sessionId.value,
      provider: provider.value,
      message: currentMessage,
      files: currentFiles,
      currentPage,
      audioTranscripts: currentAudioTranscripts,
    })
    const data = response.data.data
    sessionId.value = data.session.id
    const pendingIndex = messages.value.findIndex((item) => item.id === tempAssistant.id)
    if (pendingIndex >= 0) messages.value.splice(pendingIndex, 1, data.answer)
  } catch {
    const pendingIndex = messages.value.findIndex((item) => item.id === tempAssistant.id)
    if (pendingIndex >= 0) {
      messages.value[pendingIndex].content = '发送失败。'
      messages.value[pendingIndex].pending = false
    }
  } finally {
    sending.value = false
  }
}

const handleComposerKeydown = (event: KeyboardEvent) => {
  if (event.key !== 'Enter' || event.shiftKey || event.isComposing) return
  event.preventDefault()
  if (canSend.value) void send()
}
</script>

<template>
  <div class="floating-ai">
    <transition name="floating-ai-hint">
      <div v-if="!open && hintVisible" class="floating-ai-hint" role="status">
        询问页面相关问题
      </div>
    </transition>

    <section v-if="open" class="floating-ai-panel" aria-label="AI 事故问答">
      <header class="floating-ai-header">
        <div class="floating-ai-brand">
          <span><el-icon><ChatDotRound /></el-icon></span>
          <div>
            <strong>事故问答助手</strong>
            <small>通义千问 Qwen</small>
          </div>
        </div>
        <el-button text circle :icon="Close" aria-label="关闭 AI 事故问答" @click="open = false" />
      </header>

      <div class="floating-ai-messages">
        <div v-for="item in messages" :key="item.id" class="floating-message" :class="item.role">
          <span class="floating-message-role">{{ item.role === 'user' ? '你' : '智能体' }}</span>
          <div class="floating-message-body">
            <div class="markdown-body compact" v-html="renderMarkdown(item.content)" />
          </div>
        </div>
      </div>

      <footer class="floating-composer-area">
        <div class="floating-composer">
          <div v-if="files.length" class="floating-file-list">
            <div v-for="(file, index) in files" :key="file.name + file.size" class="floating-file">
              <el-icon><Document /></el-icon>
              <span>{{ file.name }}</span>
              <el-button text type="danger" :icon="Delete" aria-label="移除附件" @click="removeFile(index)" />
            </div>
          </div>

          <el-input
            v-model="message"
            type="textarea"
            :autosize="{ minRows: 2, maxRows: 5 }"
            resize="none"
            aria-label="输入问题"
            placeholder="结合当前页面提问"
            @keydown="handleComposerKeydown"
          />

          <div class="floating-actions">
            <div class="floating-tools">
              <input
                ref="floatingFileInput"
                class="visually-hidden-file"
                type="file"
                multiple
                accept="image/*,audio/*,.txt,.md,.pdf"
                @change="onFileChange"
              />
              <el-tooltip content="添加附件" placement="top">
                <el-button circle :icon="UploadFilled" aria-label="添加附件" @click="openFilePicker" />
              </el-tooltip>
              <el-tooltip :content="recording ? '停止录音' : '录制语音'" placement="top">
                <el-button
                  v-if="!recording"
                  circle
                  :icon="Microphone"
                  aria-label="录制语音"
                  @click="startRecording"
                />
                <el-button
                  v-else
                  circle
                  type="danger"
                  :icon="Microphone"
                  aria-label="停止录音"
                  @click="stopRecording"
                />
              </el-tooltip>
            </div>

            <el-button
              type="primary"
              class="floating-send"
              :icon="Promotion"
              :loading="sending"
              :disabled="!canSend"
              @click="send"
            >
              发送
            </el-button>
          </div>
        </div>
      </footer>
    </section>

    <el-tooltip v-else content="AI 事故问答" placement="left" effect="dark">
      <el-button class="floating-ai-button" type="primary" circle size="large" aria-label="打开 AI 事故问答" @click="open = true">
        <el-icon><ChatDotRound /></el-icon>
      </el-button>
    </el-tooltip>
  </div>
</template>

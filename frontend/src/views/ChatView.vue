<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { ChatDotRound, Delete, Document, Microphone, Promotion, UploadFilled, UserFilled } from '@element-plus/icons-vue'

import { sendChatMessage, type AudioTranscript, type ChatMessage } from '@/api/chat'
import { renderMarkdown } from '@/utils/markdown'
import { captureCurrentPageContext, shouldUseCurrentPage } from '@/utils/pageContext'
import { createSpeechTranscriber, type SpeechTranscriber } from '@/utils/speechRecognition'

interface UIMessage extends ChatMessage {
  pending?: boolean
}

const provider = ref('qwen')
const sessionId = ref('')
const message = ref('请从 PHM 和应急信息化角度分析这类事故应关注哪些数据。')
const fileInput = ref<HTMLInputElement>()
const files = ref<File[]>([])
const sending = ref(false)
const recording = ref(false)
const mediaRecorder = ref<MediaRecorder>()
const speechTranscriber = ref<SpeechTranscriber>()
const audioChunks = ref<Blob[]>([])
const audioTranscripts = ref<AudioTranscript[]>([])
const messages = ref<UIMessage[]>([
  {
    id: 'welcome',
    session_id: '',
    role: 'assistant',
    provider: 'qwen',
    content:
      '你好，我是高铁事故信息化分析与科普智能体，请问有什么可以帮到您？',
    created_at: new Date().toISOString(),
  },
])
const canSend = computed(() => Boolean(message.value.trim() || files.value.length) && !sending.value)

const openFilePicker = () => fileInput.value?.click()

const onFileChange = (event: Event) => {
  const input = event.target as HTMLInputElement
  files.value = Array.from(input.files ?? [])
  audioTranscripts.value = audioTranscripts.value.filter((item) =>
    files.value.some((file) => file.name === item.name),
  )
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
    ElMessage.warning('请输入问题、上传附件或录制语音')
    return
  }

  const currentPage = shouldUseCurrentPage(message.value) ? captureCurrentPageContext() : undefined
  const tempUser: UIMessage = {
    id: `tmp_user_${Date.now()}`,
    session_id: sessionId.value,
    role: 'user',
    provider: provider.value,
    content: message.value || '（仅上传附件）',
    created_at: new Date().toISOString(),
  }
  const tempAssistant: UIMessage = {
    id: `tmp_assistant_${Date.now()}`,
    session_id: sessionId.value,
    role: 'assistant',
    provider: provider.value,
    content: '正在分析问题与附件……',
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
  document.querySelector('.chat-messages')?.scrollTo({ top: 999999, behavior: 'smooth' })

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
    if (pendingIndex >= 0) {
      messages.value.splice(pendingIndex, 1, data.answer)
    }
    ElMessage.success(data.model_status === 'ok' ? '模型回复完成' : '模型返回配置或调用提示')
  } catch (error) {
    const pendingIndex = messages.value.findIndex((item) => item.id === tempAssistant.id)
    if (pendingIndex >= 0) {
      messages.value[pendingIndex].content = '发送失败，请确认后端服务和上传文件大小。'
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
  <section class="page-section chat-page">
    <div class="chat-workspace">
      <aside class="chat-sidebar" aria-label="智能问答侧栏">
        <div class="chat-sidebar-top">
          <span class="chat-sidebar-mark"><el-icon><ChatDotRound /></el-icon></span>
          <div>
            <strong>智能问答</strong>
            <small>事故分析专题</small>
          </div>
        </div>

        <div class="chat-sidebar-section">
          <span>建议提问</span>
          <button type="button" @click="message = '请结合当前页面内容解释一下关键风险。'">结合当前页面分析风险</button>
          <button type="button" @click="message = '请从 PHM 和应急信息化角度分析这类事故应关注哪些数据。'">PHM 与应急数据</button>
          <button type="button" @click="message = '请总结事故链路中告警闭环失效的技术原因。'">告警闭环复盘</button>
        </div>

        <div class="chat-sidebar-footer">
          <span>模型</span>
          <el-select v-model="provider" aria-label="模型选择" size="small">
            <el-option label="通义千问 Qwen" value="qwen" />
          </el-select>
        </div>
      </aside>

      <main class="chat-main-panel">
        <header class="chat-workspace-header">
          <div class="chat-workspace-title">
            <h1>事故分析与高铁信息化科普</h1>
            <p>可联网检索、读取当前页面，并支持附件与语音转写线索。</p>
          </div>
        </header>

        <div class="chat-messages" aria-live="polite">
          <div class="chat-message-stream">
            <article v-for="item in messages" :key="item.id" class="message-row" :class="[item.role, { pending: item.pending }]">
              <div class="message-avatar" aria-hidden="true">
                <el-icon v-if="item.role === 'user'"><UserFilled /></el-icon>
                <el-icon v-else><ChatDotRound /></el-icon>
              </div>
              <div class="message-content">
                <span class="message-role">{{ item.role === 'user' ? '你' : '智能体' }}</span>
                <div class="message-bubble">
                  <div class="markdown-body" v-html="renderMarkdown(item.content)" />
                </div>
              </div>
            </article>
          </div>
        </div>

        <div class="chat-composer-area">
          <div class="chat-composer">
            <div v-if="files.length" class="file-list">
              <div v-for="(file, index) in files" :key="file.name + file.size" class="file-item">
                <el-icon><Document /></el-icon>
                <span>{{ file.name }}</span>
                <small>{{ Math.ceil(file.size / 1024) }} KB</small>
                <el-tooltip content="移除附件" placement="top">
                  <el-button text type="danger" :icon="Delete" aria-label="移除附件" @click="removeFile(index)" />
                </el-tooltip>
              </div>
            </div>

            <el-input
              v-model="message"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 6 }"
              resize="none"
              aria-label="输入问题"
              placeholder="输入问题，支持结合当前页面进行分析"
              @keydown="handleComposerKeydown"
            />

            <div class="composer-actions">
              <div class="composer-tools">
                <input
                  ref="fileInput"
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
                class="composer-send"
                :icon="Promotion"
                :loading="sending"
                :disabled="!canSend"
                @click="send"
              >
                发送
              </el-button>
            </div>
          </div>
        </div>
      </main>
    </div>
  </section>
</template>

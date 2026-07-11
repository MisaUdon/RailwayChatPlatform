<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { ChatDotRound, Delete, Microphone, Picture, UploadFilled } from '@element-plus/icons-vue'

import { sendChatMessage, type ChatMessage } from '@/api/chat'
import { renderMarkdown } from '@/utils/markdown'
import { captureCurrentPageContext, shouldUseCurrentPage } from '@/utils/pageContext'

interface UIMessage extends ChatMessage {
  pending?: boolean
}

const provider = ref('qwen')
const sessionId = ref('')
const message = ref('请从 PHM 和应急信息化角度分析这类事故应关注哪些数据。')
const files = ref<File[]>([])
const sending = ref(false)
const recording = ref(false)
const mediaRecorder = ref<MediaRecorder>()
const audioChunks = ref<Blob[]>([])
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

const onFileChange = (event: Event) => {
  const input = event.target as HTMLInputElement
  files.value = Array.from(input.files ?? [])
}

const removeFile = (index: number) => {
  files.value.splice(index, 1)
}

const startRecording = async () => {
  if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
    ElMessage.warning('当前浏览器不支持录音')
    return
  }

  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    audioChunks.value = []
    const recorder = new MediaRecorder(stream)
    recorder.ondataavailable = (event) => {
      if (event.data.size > 0) audioChunks.value.push(event.data)
    }
    recorder.onstop = () => {
      stream.getTracks().forEach((track) => track.stop())
      const blob = new Blob(audioChunks.value, { type: recorder.mimeType || 'audio/webm' })
      const file = new File([blob], `voice-${Date.now()}.webm`, { type: blob.type || 'audio/webm' })
      files.value.push(file)
      recording.value = false
      ElMessage.success('语音已添加为附件')
    }
    mediaRecorder.value = recorder
    recorder.start()
    recording.value = true
  } catch {
    ElMessage.error('无法访问麦克风，请检查浏览器权限')
  }
}

const stopRecording = () => {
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
  message.value = ''
  files.value = []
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
</script>

<template>
  <section class="page-section chat-page">
    <div class="page-heading compact">
      <el-tag type="primary" effect="dark">多模态智能体</el-tag>
      <h1>事故分析与高铁信息化科普</h1>
    </div>

    <div class="chat-layout">
      <el-card shadow="never" class="chat-panel">

        <div class="chat-messages">
          <div v-for="item in messages" :key="item.id" class="message-row" :class="item.role">
            <div class="message-bubble">
              <span class="message-role">{{ item.role === 'user' ? '你' : '智能体' }}</span>
              <div class="markdown-body" v-html="renderMarkdown(item.content)" />
            </div>
          </div>
        </div>
      </el-card>

      <el-card shadow="never" class="composer-panel">
        <template #header><strong>设置</strong></template>

        <el-form label-position="top">
          <el-form-item label="模型">
            <el-select v-model="provider" class="full-width">
              <el-option label="通义千问 Qwen" value="qwen" />
            </el-select>
          </el-form-item>

          <el-form-item label="问题">
            <el-input
              v-model="message"
              type="textarea"
              :rows="7"
              resize="none"
              placeholder="请输入您的问题。"
            />
          </el-form-item>
          <div class="voice-row">
              <el-button v-if="!recording" :icon="Microphone" @click="startRecording">录制语音</el-button>
              <el-button v-else type="danger" :icon="Microphone" @click="stopRecording">停止录音</el-button>
              <small class="muted">{{ recording ? '录音中，停止后会自动加入附件。' : '语音会作为多模态附件随问题发送。' }}</small>
          </div>

          <el-form-item label="附件">
            <label class="upload-box">
              <el-icon><UploadFilled/></el-icon>
              <span>点击选择文件(图片、音频、文档)</span>
              <input type="file" multiple accept="image/*,audio/*,.txt,.md,.pdf" @change="onFileChange" />
            </label>

            <div v-if="files.length" class="file-list">
              <div v-for="(file, index) in files" :key="file.name + file.size" class="file-item">
                <el-icon><Picture /></el-icon>
                <span>{{ file.name }}</span>
                <small>{{ Math.ceil(file.size / 1024) }} KB</small>
                <el-button text type="danger" :icon="Delete" @click="removeFile(index)" />
              </div>
            </div>
          </el-form-item>

          <el-button type="primary" size="large" class="full-width" :loading="sending" @click="send">
            发送
          </el-button>
        </el-form>
      </el-card>
    </div>
  </section>
</template>

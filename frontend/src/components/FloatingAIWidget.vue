<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { ChatDotRound, Close, Delete, Microphone, Promotion, UploadFilled } from '@element-plus/icons-vue'

import { sendChatMessage, type ChatMessage } from '@/api/chat'
import { renderMarkdown } from '@/utils/markdown'
import { captureCurrentPageContext, shouldUseCurrentPage } from '@/utils/pageContext'

interface UIMessage extends ChatMessage {
  pending?: boolean
}

const open = ref(false)
const provider = ref('qwen')
const sessionId = ref('')
const message = ref('请结合当前页面内容解释一下关键风险。')
const files = ref<File[]>([])
const sending = ref(false)
const recording = ref(false)
const mediaRecorder = ref<MediaRecorder>()
const audioChunks = ref<Blob[]>([])
const messages = ref<UIMessage[]>([
  {
    id: 'floating-welcome',
    session_id: '',
    role: 'assistant',
    provider: 'qwen',
    content: '可以围绕事故事实、原因详情和高铁信息化技术进行问答，也支持录制语音作为线索附件。',
    created_at: new Date().toISOString(),
  },
])

const statusText = computed(() => (recording.value ? '正在录音' : sessionId.value || '新会话'))

const onFileChange = (event: Event) => {
  const input = event.target as HTMLInputElement
  files.value.push(...Array.from(input.files ?? []))
  input.value = ''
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
  message.value = ''
  files.value = []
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
</script>

<template>
  <div class="floating-ai">
    <el-card v-if="open" shadow="always" class="floating-ai-panel">
      <template #header>
        <div class="floating-ai-header">
          <strong><el-icon><ChatDotRound /></el-icon> AI 助手</strong>
          <div>
            <el-tag size="small" :type="recording ? 'danger' : 'info'">{{ statusText }}</el-tag>
            <el-button text :icon="Close" @click="open = false" />
          </div>
        </div>
      </template>

      <div class="floating-ai-messages">
        <div v-for="item in messages" :key="item.id" class="floating-message" :class="item.role">
          <span>{{ item.role === 'user' ? '你' : '智能体' }}</span>
          <div class="markdown-body compact" v-html="renderMarkdown(item.content)" />
        </div>
      </div>

      <el-select v-model="provider" class="full-width mb-12" size="small">
        <el-option label="通义千问 Qwen" value="qwen" />
      </el-select>

      <el-input
        v-model="message"
        type="textarea"
        :rows="3"
        resize="none"
        placeholder="输入问题，或录制语音后发送"
        @keyup.meta.enter="send"
        @keyup.ctrl.enter="send"
      />

      <div v-if="files.length" class="floating-file-list">
        <div v-for="(file, index) in files" :key="file.name + file.size" class="floating-file">
          <span>{{ file.name }}</span>
          <el-button text type="danger" :icon="Delete" @click="removeFile(index)" />
        </div>
      </div>

      <div class="floating-actions">
        <label class="icon-upload">
          <el-icon><UploadFilled /></el-icon>
          <input type="file" multiple accept="image/*,audio/*,.txt,.md,.pdf" @change="onFileChange" />
        </label>
        <el-button v-if="!recording" :icon="Microphone" @click="startRecording">录音</el-button>
        <el-button v-else type="danger" :icon="Microphone" @click="stopRecording">停止</el-button>
        <el-button type="primary" :icon="Promotion" :loading="sending" @click="send">发送</el-button>
      </div>
    </el-card>

    <el-tooltip v-else content="AI 事故问答" placement="left" effect="dark">
      <el-button class="floating-ai-button" type="primary" circle size="large" aria-label="打开 AI 事故问答" @click="open = true">
        <el-icon><ChatDotRound /></el-icon>
      </el-button>
    </el-tooltip>
  </div>
</template>

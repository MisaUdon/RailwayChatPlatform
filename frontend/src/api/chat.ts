import { http, type ApiResponse } from './http'

export interface CurrentPageContext {
  url: string
  title: string
  text: string
}

export interface AudioTranscript {
  name: string
  text: string
}

export interface ChatSession {
  id: string
  title: string
  provider: string
  created_at: string
  updated_at: string
}

export interface ChatMessage {
  id: string
  session_id: string
  role: 'user' | 'assistant'
  content: string
  provider: string
  created_at: string
}

export interface Attachment {
  id: string
  session_id: string
  message_id: string
  original_name: string
  mime_type: string
  size_bytes: number
  kind: string
  created_at: string
}

export interface ChatResponse {
  session: ChatSession
  user_message: ChatMessage
  answer: ChatMessage
  attachments: Attachment[]
  model_status: string
}

export const sendChatMessage = (payload: {
  sessionId?: string
  provider: string
  message: string
  files: File[]
  currentPage?: CurrentPageContext
  audioTranscripts?: AudioTranscript[]
}) => {
  const formData = new FormData()
  formData.set('provider', payload.provider)
  formData.set('message', payload.message)
  if (payload.sessionId) formData.set('session_id', payload.sessionId)
  if (payload.currentPage) {
    formData.set('use_current_page', 'true')
    formData.set('page_url', payload.currentPage.url)
    formData.set('page_title', payload.currentPage.title)
    formData.set('page_text', payload.currentPage.text)
  }
  if (payload.audioTranscripts?.length) {
    formData.set('audio_transcripts', JSON.stringify(payload.audioTranscripts))
  }
  payload.files.forEach((file) => formData.append('files', file))

  return http.post<ApiResponse<ChatResponse>>('/chat/messages', formData, {
    timeout: 90_000,
  })
}

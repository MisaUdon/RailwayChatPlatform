export interface SpeechTranscriber {
  start: () => void
  stop: () => void
  text: () => string
}

type SpeechRecognitionConstructor = new () => SpeechRecognitionLike

interface SpeechRecognitionLike {
  continuous: boolean
  interimResults: boolean
  lang: string
  onresult: ((event: SpeechRecognitionEventLike) => void) | null
  onend: (() => void) | null
  start: () => void
  stop: () => void
}

interface SpeechRecognitionEventLike {
  resultIndex: number
  results: ArrayLike<{
    isFinal: boolean
    0: {
      transcript: string
    }
  }>
}

interface SpeechWindow extends Window {
  SpeechRecognition?: SpeechRecognitionConstructor
  webkitSpeechRecognition?: SpeechRecognitionConstructor
}

export const createSpeechTranscriber = (lang = 'zh-CN'): SpeechTranscriber | undefined => {
  const speechWindow = window as SpeechWindow
  const Recognition = speechWindow.SpeechRecognition ?? speechWindow.webkitSpeechRecognition
  if (!Recognition) return undefined

  const recognition = new Recognition()
  recognition.continuous = true
  recognition.interimResults = true
  recognition.lang = lang

  let finalText = ''
  let interimText = ''
  let active = false

  recognition.onresult = (event) => {
    interimText = ''
    for (let index = event.resultIndex; index < event.results.length; index += 1) {
      const result = event.results[index]
      const transcript = result[0]?.transcript?.trim() ?? ''
      if (!transcript) continue
      if (result.isFinal) {
        finalText = `${finalText} ${transcript}`.trim()
      } else {
        interimText = transcript
      }
    }
  }

  recognition.onend = () => {
    active = false
  }

  return {
    start: () => {
      if (active) return
      try {
        recognition.start()
        active = true
      } catch {
        active = false
      }
    },
    stop: () => {
      if (!active) return
      try {
        recognition.stop()
      } catch {
        active = false
      }
    },
    text: () => `${finalText} ${interimText}`.trim(),
  }
}

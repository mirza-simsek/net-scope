import { computed, ref } from 'vue'
import type { MailLogEvent, MailSendDone, MailStage } from '../model/mail'

export type StageStatus = 'pending' | 'active' | 'done' | 'error'
export type SendStatus = 'idle' | 'sending' | 'done' | 'error'

export interface StageMeta {
  key: MailStage
  title: string
  hint: string
}

// Frontend'de gösterilecek aşama sırası ve kısa açıklamaları.
export const MAIL_STAGES: StageMeta[] = [
  { key: 'dns', title: 'DNS Çözümleme', hint: 'MX + A kaydı (UDP 53, elle kurulan paket)' },
  { key: 'capture', title: 'Paket Yakalama', hint: 'Gerçek trafiğin eşzamanlı gözlemi' },
  { key: 'tcp', title: 'TCP Bağlantı', hint: 'Üçlü el sıkışma (SYN/SYN-ACK/ACK)' },
  { key: 'greeting', title: 'Selamlaşma', hint: '220 banner + EHLO yetenekleri' },
  { key: 'tls', title: 'TLS', hint: 'STARTTLS + el sıkışması' },
  { key: 'auth', title: 'Kimlik Doğrulama', hint: 'AUTH LOGIN (base64)' },
  { key: 'envelope', title: 'Zarf', hint: 'MAIL FROM / RCPT TO' },
  { key: 'content', title: 'İçerik', hint: 'DATA + RFC 5322 mesaj + nokta' },
  { key: 'close', title: 'Kapanış', hint: 'QUIT + FIN/ACK' },
]

const logs = ref<MailLogEvent[]>([])
const sendStatus = ref<SendStatus>('idle')
const errorMessage = ref('')
const summary = ref<MailSendDone | null>(null)

const stageStatuses = ref<Record<MailStage, StageStatus>>(createInitialStages())

const isSending = computed(() => sendStatus.value === 'sending')
const hasActivity = computed(() => logs.value.length > 0 || sendStatus.value !== 'idle')

function createInitialStages(): Record<MailStage, StageStatus> {
  return {
    dns: 'pending',
    capture: 'pending',
    tcp: 'pending',
    greeting: 'pending',
    tls: 'pending',
    auth: 'pending',
    envelope: 'pending',
    content: 'pending',
    close: 'pending',
  }
}

function reset() {
  logs.value = []
  errorMessage.value = ''
  summary.value = null
  stageStatuses.value = createInitialStages()
}

function startSending() {
  reset()
  sendStatus.value = 'sending'
}

function addLog(event: MailLogEvent) {
  logs.value.push(event)

  // Yakalama aşaması, gönderim akışına paralel yaşar; ana zinciri kilitlememesi
  // için sadece 'error' durumunu değiştirir, akışı 'active' yapar.
  if (event.direction === 'hata') {
    stageStatuses.value[event.stage] = 'error'
    return
  }

  // Bir aşamadan olay geldiyse o aşamayı 'active', önceki tüm (capture hariç)
  // aşamaları 'done' say.
  const currentIndex = MAIL_STAGES.findIndex((stage) => stage.key === event.stage)
  if (currentIndex === -1) {
    return
  }

  for (let i = 0; i < currentIndex; i += 1) {
    const stage = MAIL_STAGES[i].key
    if (stage === 'capture') {
      continue
    }
    if (stageStatuses.value[stage] !== 'error') {
      stageStatuses.value[stage] = 'done'
    }
  }

  if (stageStatuses.value[event.stage] !== 'error') {
    stageStatuses.value[event.stage] = 'active'
  }
}

function finishSuccess(done: MailSendDone) {
  summary.value = done
  sendStatus.value = 'done'
  for (const stage of MAIL_STAGES) {
    if (stageStatuses.value[stage.key] === 'active' || stageStatuses.value[stage.key] === 'pending') {
      // Yakalama aşamasını, açıkça hata almadıysa 'done' yerine olduğu gibi bırak.
      if (stage.key === 'capture' && stageStatuses.value[stage.key] === 'pending') {
        continue
      }
      stageStatuses.value[stage.key] = 'done'
    }
  }
}

function finishError(message: string) {
  errorMessage.value = message
  sendStatus.value = 'error'
  const activeStage = MAIL_STAGES.find((stage) => stageStatuses.value[stage.key] === 'active')
  if (activeStage) {
    stageStatuses.value[activeStage.key] = 'error'
  }
}

export function useMailSenderStore() {
  return {
    addLog,
    errorMessage,
    finishError,
    finishSuccess,
    hasActivity,
    isSending,
    logs,
    reset,
    sendStatus,
    stageStatuses,
    startSending,
    summary,
  }
}

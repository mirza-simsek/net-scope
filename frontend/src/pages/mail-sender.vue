<script setup lang="ts">
import { Mail } from '@lucide/vue'
import { reactive } from 'vue'
import MailLogTerminal from '../components/mail/MailLogTerminal.vue'
import MailSendForm from '../components/mail/MailSendForm.vue'
import MailSendSummary from '../components/mail/MailSendSummary.vue'
import MailStageStepper from '../components/mail/MailStageStepper.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { MailSendRequest } from '../model/mail'
import { sendMail } from '../services/mail-sender'
import { useMailSenderStore } from '../store/mail-sender'

const form = reactive<MailSendRequest>({
  to: 'info@xlog.com.tr',
  subject: 'Sıfırdan SMTP ile gönderim',
  body: 'Baştan sona tüm aşamaları kendim yazarak, Go ile mail attım.',
  mxHost: 'mail.arjeta.com.tr',
})

const {
  addLog,
  errorMessage,
  finishError,
  finishSuccess,
  hasActivity,
  isSending,
  logs,
  stageStatuses,
  startSending,
  summary,
} = useMailSenderStore()

async function runSend() {
  if (isSending.value) {
    return
  }

  startSending()

  try {
    await sendMail({ ...form }, (message) => {
      if (message.type === 'log') {
        addLog(message)
      } else if (message.type === 'done') {
        finishSuccess(message)
      } else if (message.type === 'error') {
        finishError(message.message)
      }
    })
  } catch (error) {
    finishError(error instanceof Error ? error.message : 'Mail gönderimi başarısız oldu')
  }
}
</script>

<template>
  <div class="grid gap-4">
    <ToolCard eyebrow="Ağ" title="Mail Gönderici (SMTP)" :icon="Mail">
      <MailSendForm v-model:form="form" :is-sending="isSending" @submit="runSend" />
    </ToolCard>

    <ToolCard v-if="hasActivity" eyebrow="Protokol" title="Gönderim Akışı" :icon="Mail">
      <MailStageStepper :statuses="stageStatuses" />
      <MailSendSummary :summary="summary" :error="errorMessage" />
      <MailLogTerminal :logs="logs" />
    </ToolCard>
  </div>
</template>

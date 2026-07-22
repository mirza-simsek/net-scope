<script setup lang="ts">
import { CircleCheck, TriangleAlert } from '@lucide/vue'
import type { MailSendDone } from '../../model/mail'

defineProps<{
  summary: MailSendDone | null
  error: string
}>()
</script>

<template>
  <div v-if="error" class="mx-5 mb-5 flex items-start gap-3 rounded-md border border-danger/40 bg-danger-bg p-4">
    <TriangleAlert :size="20" class="mt-0.5 shrink-0 text-danger" />
    <div class="min-w-0">
      <p class="text-sm font-semibold text-danger">Gönderim başarısız</p>
      <p class="mt-1 break-words font-mono text-xs text-ink-secondary">{{ error }}</p>
    </div>
  </div>

  <div v-else-if="summary" class="mx-5 mb-5 rounded-md border border-success/40 bg-success-bg p-4">
    <div class="flex items-center gap-3">
      <CircleCheck :size="20" class="shrink-0 text-success" />
      <p class="text-sm font-semibold text-success">
        Mail kuyruğa alındı — {{ summary.to }}
      </p>
    </div>

    <dl class="mt-3 grid gap-x-6 gap-y-2 text-xs sm:grid-cols-2">
      <div class="flex flex-col gap-0.5">
        <dt class="font-semibold uppercase tracking-label text-ink-muted">Kuyruk Cevabı</dt>
        <dd class="break-words font-mono text-ink-secondary">{{ summary.queueLine || '—' }}</dd>
      </div>
      <div class="flex flex-col gap-0.5">
        <dt class="font-semibold uppercase tracking-label text-ink-muted">Nihai MX Sunucusu</dt>
        <dd class="break-words font-mono text-ink-secondary">{{ summary.mxHost || 'çözülemedi' }}</dd>
      </div>
      <div class="flex flex-col gap-0.5">
        <dt class="font-semibold uppercase tracking-label text-ink-muted">Message-ID</dt>
        <dd class="break-words font-mono text-ink-secondary">{{ summary.messageId }}</dd>
      </div>
      <div class="flex flex-col gap-0.5">
        <dt class="font-semibold uppercase tracking-label text-ink-muted">Süre</dt>
        <dd class="font-mono text-ink-secondary">{{ summary.durationMs }} ms · {{ summary.sentAt }}</dd>
      </div>
    </dl>
  </div>
</template>

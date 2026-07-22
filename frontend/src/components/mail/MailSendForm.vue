<script setup lang="ts">
import { RefreshCw, Send } from '@lucide/vue'
import type { MailSendRequest } from '../../model/mail'
import FieldLabel from '../ui/FieldLabel.vue'

defineProps<{
  isSending: boolean
}>()

const form = defineModel<MailSendRequest>('form', { required: true })
const emit = defineEmits<{
  submit: []
}>()
</script>

<template>
  <form class="grid gap-4 p-5" @submit.prevent="emit('submit')">
    <div class="grid gap-4 md:grid-cols-2">
      <FieldLabel label="Alıcı">
        <input
          v-model="form.to"
          type="email"
          autocomplete="off"
          placeholder="info@xlog.com.tr"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
      </FieldLabel>

      <FieldLabel label="Konu">
        <input
          v-model="form.subject"
          type="text"
          autocomplete="off"
          placeholder="Test maili"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
      </FieldLabel>
    </div>

    <FieldLabel label="MX Sunucusu (opsiyonel — boşsa DNS'ten çözülür)">
      <input
        v-model="form.mxHost"
        type="text"
        autocomplete="off"
        placeholder="mail.arjeta.com.tr"
        class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
      >
    </FieldLabel>

    <FieldLabel label="Mesaj Gövdesi">
      <textarea
        v-model="form.body"
        rows="4"
        placeholder="Baştan sona tüm aşamaları kendim yazarak, Go ile mail attım."
        class="w-full resize-y rounded-sm border border-border bg-surface px-3 py-2.5 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
      />
    </FieldLabel>

    <div class="flex flex-wrap items-center gap-3">
      <button
        class="inline-flex min-h-11 items-center gap-2 rounded-sm bg-primary px-4 text-sm font-semibold text-white transition enabled:hover:bg-primary-hover enabled:active:bg-primary-active focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:bg-subtle disabled:text-ink-muted"
        type="submit"
        :disabled="isSending"
      >
        <RefreshCw v-if="isSending" class="animate-spin" :size="18" />
        <Send v-else :size="18" />
        {{ isSending ? 'Gönderiliyor' : 'Maili Gönder' }}
      </button>

      <p class="text-xs text-ink-muted">
        SMTP diyaloğunun her byte'ı kütüphanesiz, elle üretilir ve aşağıda canlı akar.
      </p>
    </div>
  </form>
</template>

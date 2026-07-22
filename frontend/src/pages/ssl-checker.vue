<script setup lang="ts">
import { ShieldCheck } from '@lucide/vue'
import { reactive, ref } from 'vue'
import SslCheckForm from '../components/ssl/SslCheckForm.vue'
import SslCheckResult from '../components/ssl/SslCheckResult.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { SslCheckRequest, SslCheckResponse } from '../model/network'
import { checkSsl } from '../services/ssl-checker'

const sslState = reactive<SslCheckRequest>({
  target: 'example.com',
  port: 443,
})

const sslResult = ref<SslCheckResponse | null>(null)
const sslError = ref('')
const isCheckingSsl = ref(false)

async function runSslCheck() {
  sslError.value = ''
  sslResult.value = null
  isCheckingSsl.value = true

  try {
    sslResult.value = await checkSsl({
      target: sslState.target,
      port: Number(sslState.port),
    })
  } catch (error) {
    sslError.value = error instanceof Error ? error.message : 'SSL sertifika kontrolü başarısız oldu'
  } finally {
    isCheckingSsl.value = false
  }
}
</script>

<template>
  <ToolCard eyebrow="Güvenlik" title="SSL Sertifika Kontrolü" :icon="ShieldCheck">
    <SslCheckForm v-model:form="sslState" :is-checking="isCheckingSsl" @submit="runSslCheck" />
    <SslCheckResult
      :error="sslError"
      :port="sslState.port"
      :result="sslResult"
      :target="sslState.target"
    />
  </ToolCard>
</template>

<script setup lang="ts">
import { Network } from '@lucide/vue'
import { reactive, ref } from 'vue'
import DnsCheckForm from '../components/dns/DnsCheckForm.vue'
import DnsCheckResult from '../components/dns/DnsCheckResult.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { DnsCheckRequest, DnsCheckResponse } from '../model/network'
import { checkDns } from '../services/dns-checker'

const dnsState = reactive<DnsCheckRequest>({
  domain: 'example.com',
  recordType: 'A',
})

const dnsResult = ref<DnsCheckResponse | null>(null)
const dnsError = ref('')
const isCheckingDns = ref(false)

async function runDnsCheck() {
  dnsError.value = ''
  dnsResult.value = null
  isCheckingDns.value = true

  try {
    dnsResult.value = await checkDns({
      domain: dnsState.domain,
      recordType: dnsState.recordType,
    })
  } catch (error) {
    dnsError.value = error instanceof Error ? error.message : 'DNS sorgusu başarısız oldu'
  } finally {
    isCheckingDns.value = false
  }
}
</script>

<template>
  <ToolCard eyebrow="Ağ" title="DNS Yayılım Kontrolü" :icon="Network">
    <DnsCheckForm v-model:form="dnsState" :is-checking="isCheckingDns" @submit="runDnsCheck" />
    <DnsCheckResult :error="dnsError" :result="dnsResult" />
  </ToolCard>
</template>

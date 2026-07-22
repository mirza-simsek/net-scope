<script setup lang="ts">
import { FileSearch } from '@lucide/vue'
import { reactive, ref } from 'vue'
import ToolCard from '../components/ui/ToolCard.vue'
import WhoisForm from '../components/whois/WhoisForm.vue'
import WhoisResult from '../components/whois/WhoisResult.vue'
import type { WhoisRequest, WhoisResponse } from '../model/network'
import { lookupWhois } from '../services/whois'

const whoisState = reactive<WhoisRequest>({
  domain: 'example.com',
})

const whoisResult = ref<WhoisResponse | null>(null)
const whoisError = ref('')
const isLookingUp = ref(false)

async function runWhoisLookup() {
  whoisError.value = ''
  whoisResult.value = null
  isLookingUp.value = true

  try {
    whoisResult.value = await lookupWhois({
      domain: whoisState.domain,
    })
  } catch (error) {
    whoisError.value = error instanceof Error ? error.message : 'Whois sorgusu başarısız oldu'
  } finally {
    isLookingUp.value = false
  }
}
</script>

<template>
  <ToolCard eyebrow="Domain" title="Whois Sorgulama" :icon="FileSearch">
    <WhoisForm v-model:form="whoisState" :is-looking-up="isLookingUp" @submit="runWhoisLookup" />
    <WhoisResult
      :domain="whoisState.domain"
      :error="whoisError"
      :result="whoisResult"
    />
  </ToolCard>
</template>

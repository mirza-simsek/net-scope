<script setup lang="ts">
import { Globe, RefreshCw } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import MyIpDetails from '../components/ip/MyIpDetails.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { MyIPResponse } from '../model/network'
import { getMyIP } from '../services/my-ip'

const result = ref<MyIPResponse | null>(null)
const error = ref('')
const isLoading = ref(false)
const copied = ref(false)

async function fetchMyIP() {
  error.value = ''
  isLoading.value = true

  try {
    result.value = await getMyIP()
  } catch (err) {
    result.value = null
    error.value = err instanceof Error ? err.message : 'IP adresi tespit edilemedi'
  } finally {
    isLoading.value = false
  }
}

async function copyIp() {
  if (!result.value) {
    return
  }

  await navigator.clipboard.writeText(result.value.ip)
  copied.value = true

  window.setTimeout(() => {
    copied.value = false
  }, 1400)
}

onMounted(fetchMyIP)
</script>

<template>
  <ToolCard eyebrow="Ağ Bilgisi" title="IP Adresim" :icon="Globe">
    <template #actions>
      <button
        class="grid size-9 place-items-center rounded-sm border border-border bg-surface text-ink-secondary transition hover:bg-subtle focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring disabled:opacity-60"
        type="button"
        title="Yenile"
        :disabled="isLoading"
        @click="fetchMyIP"
      >
        <RefreshCw :class="{ 'animate-spin': isLoading }" :size="16" />
      </button>
    </template>

    <MyIpDetails :copied="copied" :error="error" :is-loading="isLoading" :result="result" @copy="copyIp" />
  </ToolCard>
</template>

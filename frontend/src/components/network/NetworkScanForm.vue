<script setup lang="ts">
import { LocateFixed, RefreshCw, Search } from '@lucide/vue'
import type { NetworkScanFormState } from '../../model/network'
import FieldLabel from '../ui/FieldLabel.vue'

defineProps<{
  isFindingLocalNetwork: boolean
  isScanning: boolean
}>()

const form = defineModel<NetworkScanFormState>('form', { required: true })
const emit = defineEmits<{
  scanLocal: []
  submit: []
}>()
</script>

<template>
  <form class="grid gap-4 p-5" @submit.prevent="emit('submit')">
    <div class="grid gap-4 md:grid-cols-[minmax(0,1fr)_minmax(140px,0.35fr)]">
      <FieldLabel label="IP Aralığı">
        <input
          v-model="form.range"
          type="text"
          inputmode="decimal"
          placeholder="Örneğin: 192.168.1.1-100, 192.168.1.200"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
      </FieldLabel>

      <FieldLabel label="Timeout">
        <select
          v-model.number="form.timeoutMs"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
          <option :value="500">500 ms</option>
          <option :value="1000">1 saniye</option>
          <option :value="3000">3 saniye</option>
        </select>
      </FieldLabel>
    </div>

    <div class="flex flex-wrap gap-3">
      <button
        class="inline-flex min-h-11 items-center gap-2 rounded-sm border border-border bg-surface px-4 text-sm font-semibold text-primary transition enabled:hover:bg-primary-subtle enabled:active:bg-primary-pressed focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:text-ink-muted"
        type="button"
        :disabled="isScanning || isFindingLocalNetwork"
        @click="emit('scanLocal')"
      >
        <RefreshCw v-if="isFindingLocalNetwork" class="animate-spin" :size="18" />
        <LocateFixed v-else :size="18" />
        {{ isFindingLocalNetwork ? 'Ağ bulunuyor' : 'Kendi Ağımı Tara' }}
      </button>

      <button
        class="inline-flex min-h-11 items-center gap-2 rounded-sm bg-primary px-4 text-sm font-semibold text-white transition enabled:hover:bg-primary-hover enabled:active:bg-primary-active focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:bg-subtle disabled:text-ink-muted"
        type="submit"
        :disabled="isScanning || isFindingLocalNetwork"
      >
        <RefreshCw v-if="isScanning && !isFindingLocalNetwork" class="animate-spin" :size="18" />
        <Search v-else :size="18" />
        {{ isScanning && !isFindingLocalNetwork ? 'Taranıyor' : 'Tara' }}
      </button>
    </div>
  </form>
</template>

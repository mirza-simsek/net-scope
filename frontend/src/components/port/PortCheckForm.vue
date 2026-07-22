<script setup lang="ts">
import { RefreshCw, Search } from '@lucide/vue'
import type { PortCheckRequest } from '../../model/network'
import FieldLabel from '../ui/FieldLabel.vue'

defineProps<{
  isChecking: boolean
}>()

const form = defineModel<PortCheckRequest>('form', { required: true })
const emit = defineEmits<{
  submit: []
}>()

const commonPorts = [
  { label: 'HTTP', port: 80 },
  { label: 'HTTPS', port: 443 },
  { label: 'SSH', port: 22 },
  { label: 'RDP', port: 3389 },
  { label: 'DNS', port: 53 },
  { label: 'SMTP', port: 25 },
  { label: 'MySQL', port: 3306 },
  { label: 'VNC', port: 5900 },
]
</script>

<template>
  <form class="grid gap-4 p-5" @submit.prevent="emit('submit')">
    <div class="grid gap-4 md:grid-cols-[minmax(0,1fr)_minmax(120px,0.35fr)_minmax(140px,0.4fr)]">
      <FieldLabel label="Hedef IP / Domain">
        <input
          v-model="form.target"
          type="text"
          autocomplete="off"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
      </FieldLabel>

      <FieldLabel label="Port">
        <input
          v-model.number="form.port"
          type="number"
          min="1"
          max="65535"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
      </FieldLabel>

      <FieldLabel label="Timeout">
        <select
          v-model.number="form.timeoutMs"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
          <option :value="1000">1 saniye</option>
          <option :value="3000">3 saniye</option>
          <option :value="5000">5 saniye</option>
        </select>
      </FieldLabel>
    </div>

    <div class="flex flex-wrap items-center gap-3">
      <button
        class="inline-flex min-h-11 items-center gap-2 rounded-sm bg-primary px-4 text-sm font-semibold text-white transition enabled:hover:bg-primary-hover enabled:active:bg-primary-active focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:bg-subtle disabled:text-ink-muted"
        type="submit"
        :disabled="isChecking"
      >
        <RefreshCw v-if="isChecking" class="animate-spin" :size="18" />
        <Search v-else :size="18" />
        {{ isChecking ? 'Kontrol ediliyor' : 'Port Kontrol Et' }}
      </button>

      <div class="flex min-w-0 flex-wrap gap-2" aria-label="Yaygın portlar">
        <button
          v-for="item in commonPorts"
          :key="item.port"
          type="button"
          class="inline-flex min-h-9 items-center gap-2 rounded-sm border px-3 text-xs font-semibold transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring"
          :class="form.port === item.port
            ? 'border-primary/30 bg-primary-subtle text-primary'
            : 'border-border bg-surface text-ink-secondary hover:bg-subtle hover:text-ink'"
          @click="form.port = item.port"
        >
          {{ item.label }}
          <span class="font-mono text-[11px] opacity-75">{{ item.port }}</span>
        </button>
      </div>
    </div>
  </form>
</template>

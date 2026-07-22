<script setup lang="ts">
import { CheckCircle2, Search, TriangleAlert, XCircle } from '@lucide/vue'
import { computed } from 'vue'
import type { PortCheckResponse } from '../../model/network'

const props = defineProps<{
  error: string
  port: number
  result: PortCheckResponse | null
  target: string
}>()

const statusIcon = computed(() => {
  if (!props.result) {
    return props.error ? TriangleAlert : Search
  }

  if (props.result.status === 'open') {
    return CheckCircle2
  }

  if (props.result.status === 'timeout') {
    return TriangleAlert
  }

  return XCircle
})

const toneClass = computed(() => {
  if (props.result?.status === 'open') {
    return 'border-success/20 bg-success-bg text-success shadow-[inset_3px_0_0_var(--color-success)]'
  }

  if (props.result?.status === 'timeout' || props.error) {
    return 'border-warning/20 bg-warning-bg text-warning shadow-[inset_3px_0_0_var(--color-warning)]'
  }

  if (props.result?.status === 'closed') {
    return 'border-danger/20 bg-danger-bg text-danger shadow-[inset_3px_0_0_var(--color-danger)]'
  }

  return 'border-border bg-subtle text-ink-secondary'
})

function formatDate(value: string) {
  return new Intl.DateTimeFormat('tr-TR', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).format(new Date(value))
}

function formatStatus(status: PortCheckResponse['status']) {
  const labels: Record<PortCheckResponse['status'], string> = {
    closed: 'Kapalı',
    open: 'Açık',
    timeout: 'Zaman aşımı',
  }

  return labels[status]
}
</script>

<template>
  <div class="mx-5 mb-5 flex items-center gap-3 rounded-sm border px-4 py-3" :class="toneClass">
    <component :is="statusIcon" class="shrink-0" :size="22" />

    <div class="min-w-0">
      <strong v-if="result" class="block truncate text-sm">
        {{ result.target }}:{{ result.port }} - {{ formatStatus(result.status) }}
      </strong>
      <strong v-else-if="error" class="block truncate text-sm">Kontrol başarısız</strong>
      <strong v-else class="block truncate text-sm">Hazır</strong>

      <span v-if="result" class="mt-1 block text-xs opacity-85">
        {{ result.message }} - {{ result.durationMs }} ms - {{ formatDate(result.checkedAt) }}
      </span>
      <span v-else-if="error" class="mt-1 block text-xs opacity-85">{{ error }}</span>
      <span v-else class="mt-1 block text-xs opacity-85">{{ target }}:{{ port }}</span>
    </div>
  </div>
</template>

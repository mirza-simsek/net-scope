<script setup lang="ts">
import { CheckCircle2, FileSearch, TriangleAlert } from '@lucide/vue'
import { computed } from 'vue'
import type { WhoisResponse } from '../../model/network'

const props = defineProps<{
  domain: string
  error: string
  result: WhoisResponse | null
}>()

const statusIcon = computed(() => {
  if (props.result) {
    return CheckCircle2
  }
  return props.error ? TriangleAlert : FileSearch
})

const toneClass = computed(() => {
  if (props.result) {
    return 'border-success/20 bg-success-bg text-success shadow-[inset_3px_0_0_var(--color-success)]'
  }

  if (props.error) {
    return 'border-warning/20 bg-warning-bg text-warning shadow-[inset_3px_0_0_var(--color-warning)]'
  }

  return 'border-border bg-subtle text-ink-secondary'
})

// Whois tarih formatları registry'ye göre değişir; parse edilemeyen değer olduğu gibi gösterilir.
function formatDate(value: string) {
  if (!value) {
    return '-'
  }

  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime())) {
    return value
  }

  return new Intl.DateTimeFormat('tr-TR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(parsed)
}
</script>

<template>
  <div class="mx-5 mb-5 grid gap-4 rounded-sm border px-4 py-3" :class="toneClass">
    <div class="flex items-center gap-3">
      <component :is="statusIcon" class="shrink-0" :size="22" />

      <div class="min-w-0">
        <strong v-if="result" class="block truncate text-sm">{{ result.domain }} - Kayıt bulundu</strong>
        <strong v-else-if="error" class="block truncate text-sm">Sorgu başarısız</strong>
        <strong v-else class="block truncate text-sm">Hazır</strong>

        <span v-if="result" class="mt-1 block text-xs opacity-85">{{ result.whoisServer }} sunucusundan {{ result.durationMs }} ms içinde alındı</span>
        <span v-else-if="error" class="mt-1 block text-xs opacity-85">{{ error }}</span>
        <span v-else class="mt-1 block text-xs opacity-85">{{ domain || 'Bir domain girin' }}</span>
      </div>
    </div>

    <div v-if="result" class="grid gap-3 border-t border-current/10 pt-3 sm:grid-cols-2 lg:grid-cols-4">
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Kayıt Operatörü (Registrar)</span>
        <span class="block truncate text-sm font-medium">{{ result.registrar || '-' }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Kayıt Tarihi</span>
        <span class="block truncate font-mono text-sm font-medium">{{ formatDate(result.createdAt) }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Son Güncelleme</span>
        <span class="block truncate font-mono text-sm font-medium">{{ formatDate(result.updatedAt) }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Bitiş Tarihi</span>
        <span class="block truncate font-mono text-sm font-medium">{{ formatDate(result.expiresAt) }}</span>
      </div>
    </div>

    <div v-if="result && result.nameServers.length" class="grid gap-2 border-t border-current/10 pt-3">
      <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Name Server'lar</span>
      <div class="flex flex-wrap gap-2">
        <span
          v-for="nameServer in result.nameServers"
          :key="nameServer"
          class="inline-flex items-center rounded-sm border border-current/20 px-2 py-1 font-mono text-xs font-medium"
        >{{ nameServer }}</span>
      </div>
    </div>

    <div v-if="result && result.status.length" class="grid gap-2 border-t border-current/10 pt-3">
      <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Domain Durumu</span>
      <div class="flex flex-wrap gap-2">
        <span
          v-for="status in result.status"
          :key="status"
          class="inline-flex items-center rounded-sm border border-current/20 px-2 py-1 font-mono text-xs font-medium"
        >{{ status }}</span>
      </div>
    </div>

    <div v-if="result" class="grid gap-2 border-t border-current/10 pt-3">
      <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Ham Whois Cevabı</span>
      <pre class="max-h-96 overflow-auto rounded-sm border border-current/10 bg-surface p-3 font-mono text-xs leading-relaxed text-ink">{{ result.raw }}</pre>
    </div>
  </div>
</template>

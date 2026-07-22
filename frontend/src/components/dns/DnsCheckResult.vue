<script setup lang="ts">
import { CheckCircle2, Globe2, TriangleAlert, XCircle } from '@lucide/vue'
import { computed } from 'vue'
import type { DnsCheckResponse, DnsServerResult } from '../../model/network'
import DnsWorldMap from './DnsWorldMap.vue'

const props = defineProps<{
  error: string
  result: DnsCheckResponse | null
}>()

const successServers = computed(() => props.result?.servers.filter((server) => server.status === 'success') ?? [])
const notFoundServers = computed(() => props.result?.servers.filter((server) => server.status === 'not_found') ?? [])

// A/AAAA kayıtlarında CDN/GeoDNS kullanan domainler her resolver'a farklı IP
// döndürür; bu yüzden değer farklılığı adres kayıtlarında yayılım sorunu sayılmaz.
// Gerçek yayılım sinyali, kaydın bazı sunucularda bulunup bazılarında bulunamamasıdır.
const isAddressRecord = computed(() => props.result?.recordType === 'A' || props.result?.recordType === 'AAAA')

const hasMixedPresence = computed(() => successServers.value.length > 0 && notFoundServers.value.length > 0)

const hasValueMismatch = computed(() => {
  const sets = new Set(successServers.value.map((server) => server.values.join('\n')))
  return sets.size > 1
})

type Tone = 'neutral' | 'success' | 'warning' | 'danger'

const tone = computed<Tone>(() => {
  if (props.error) {
    return 'warning'
  }

  if (!props.result) {
    return 'neutral'
  }

  if (successServers.value.length === 0) {
    return 'danger'
  }

  if (hasMixedPresence.value || (hasValueMismatch.value && !isAddressRecord.value)) {
    return 'warning'
  }

  return 'success'
})

const statusIcon = computed(() => {
  const icons: Record<Tone, typeof Globe2> = {
    neutral: Globe2,
    success: CheckCircle2,
    warning: TriangleAlert,
    danger: XCircle,
  }

  return icons[tone.value]
})

const toneClass = computed(() => {
  const classes: Record<Tone, string> = {
    neutral: 'border-border bg-subtle text-ink-secondary',
    success: 'border-success/20 bg-success-bg text-success shadow-[inset_3px_0_0_var(--color-success)]',
    warning: 'border-warning/20 bg-warning-bg text-warning shadow-[inset_3px_0_0_var(--color-warning)]',
    danger: 'border-danger/20 bg-danger-bg text-danger shadow-[inset_3px_0_0_var(--color-danger)]',
  }

  return classes[tone.value]
})

const summaryText = computed(() => {
  if (!props.result) {
    return ''
  }

  if (successServers.value.length === 0) {
    return notFoundServers.value.length === props.result.servers.length
      ? 'Kayıt hiçbir sunucuda bulunamadı'
      : 'Hiçbir sunucudan kayıt alınamadı'
  }

  if (hasMixedPresence.value) {
    return 'Kayıt bazı sunucularda bulundu, bazılarında bulunamadı — yayılım henüz tamamlanmamış olabilir'
  }

  if (hasValueMismatch.value) {
    return isAddressRecord.value
      ? 'Sunucular farklı IP\'ler döndürüyor — CDN/GeoDNS kullanan domainlerde bu normaldir'
      : 'Sunucular farklı değerler döndürüyor — yayılım henüz tamamlanmamış olabilir'
  }

  return 'Tüm yanıt veren sunucular aynı değerleri döndürüyor'
})

function rowIcon(status: DnsServerResult['status']) {
  const icons: Record<DnsServerResult['status'], typeof CheckCircle2> = {
    success: CheckCircle2,
    not_found: TriangleAlert,
    error: XCircle,
  }

  return icons[status]
}

function rowIconClass(status: DnsServerResult['status']) {
  const classes: Record<DnsServerResult['status'], string> = {
    success: 'text-success',
    not_found: 'text-warning',
    error: 'text-danger',
  }

  return classes[status]
}
</script>

<template>
  <div class="mx-5 mb-5 grid gap-4">
    <div class="grid gap-1 rounded-sm border px-4 py-3" :class="toneClass">
      <div class="flex items-center gap-3">
        <component :is="statusIcon" class="shrink-0" :size="22" />

        <div class="min-w-0">
          <strong v-if="result" class="block truncate text-sm">
            {{ result.domain }} — {{ result.recordType }} kaydı ({{ successServers.length }}/{{ result.servers.length }} sunucuda bulundu)
          </strong>
          <strong v-else-if="error" class="block truncate text-sm">Sorgu başarısız</strong>
          <strong v-else class="block truncate text-sm">Hazır</strong>

          <span v-if="result" class="mt-1 block text-xs opacity-85">{{ summaryText }} · {{ result.durationMs }} ms</span>
          <span v-else-if="error" class="mt-1 block text-xs opacity-85">{{ error }}</span>
          <span v-else class="mt-1 block text-xs opacity-85">Domain girin ve kayıt tipini seçin</span>
        </div>
      </div>
    </div>

    <DnsWorldMap v-if="result" :servers="result.servers" />

    <div v-if="result" class="overflow-x-auto rounded-md border border-border">
      <table class="w-full min-w-[720px] text-left text-sm">
        <thead class="border-b border-border bg-subtle text-xs font-semibold uppercase tracking-table text-ink-muted">
          <tr>
            <th class="px-4 py-3">Sunucu</th>
            <th class="px-4 py-3">Lokasyon</th>
            <th class="px-4 py-3">IP</th>
            <th class="px-4 py-3">Sonuç</th>
            <th class="px-4 py-3 text-right">Süre</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border bg-surface">
          <tr
            v-for="server in result.servers"
            :key="server.ip"
            class="text-ink-secondary transition-colors hover:bg-subtle"
          >
            <td class="px-4 py-3 font-semibold text-ink">{{ server.server }}</td>
            <td class="px-4 py-3">{{ server.location }}</td>
            <td class="px-4 py-3 font-mono text-xs">{{ server.ip }}</td>
            <td class="px-4 py-3">
              <div class="flex items-start gap-2">
                <component :is="rowIcon(server.status)" class="mt-0.5 shrink-0" :class="rowIconClass(server.status)" :size="16" />

                <div v-if="server.status === 'success'" class="grid gap-0.5">
                  <span v-for="value in server.values" :key="value" class="break-all font-mono text-xs font-medium text-ink">
                    {{ value }}
                  </span>
                </div>
                <span v-else class="text-xs font-medium" :class="rowIconClass(server.status)">{{ server.message }}</span>
              </div>
            </td>
            <td class="px-4 py-3 text-right font-mono">{{ server.durationMs }} ms</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

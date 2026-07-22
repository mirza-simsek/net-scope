<script setup lang="ts">
import { CheckCircle2, ShieldCheck, TriangleAlert, XCircle } from '@lucide/vue'
import { computed } from 'vue'
import type { SslCheckResponse } from '../../model/network'

const props = defineProps<{
  error: string
  port: number
  result: SslCheckResponse | null
  target: string
}>()

const statusIcon = computed(() => {
  if (!props.result) {
    return props.error ? TriangleAlert : ShieldCheck
  }

  if (props.result.status === 'valid') {
    return CheckCircle2
  }

  if (props.result.status === 'expiring_soon') {
    return TriangleAlert
  }

  return XCircle
})

const toneClass = computed(() => {
  if (props.result?.status === 'valid') {
    return 'border-success/20 bg-success-bg text-success shadow-[inset_3px_0_0_var(--color-success)]'
  }

  if (props.result?.status === 'expiring_soon' || props.error) {
    return 'border-warning/20 bg-warning-bg text-warning shadow-[inset_3px_0_0_var(--color-warning)]'
  }

  if (props.result?.status === 'expired' || props.result?.status === 'invalid') {
    return 'border-danger/20 bg-danger-bg text-danger shadow-[inset_3px_0_0_var(--color-danger)]'
  }

  return 'border-border bg-subtle text-ink-secondary'
})

function formatDate(value: string) {
  return new Intl.DateTimeFormat('tr-TR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(new Date(value))
}

function formatStatus(status: SslCheckResponse['status']) {
  const labels: Record<SslCheckResponse['status'], string> = {
    expired: 'Süresi Dolmuş',
    expiring_soon: 'Süresi Yaklaşıyor',
    invalid: 'Geçersiz',
    valid: 'Geçerli',
  }

  return labels[status]
}
</script>

<template>
  <div class="mx-5 mb-5 grid gap-4 rounded-sm border px-4 py-3" :class="toneClass">
    <div class="flex items-center gap-3">
      <component :is="statusIcon" class="shrink-0" :size="22" />

      <div class="min-w-0">
        <strong v-if="result" class="block truncate text-sm">
          {{ result.target }}:{{ result.port }} - {{ formatStatus(result.status) }}
        </strong>
        <strong v-else-if="error" class="block truncate text-sm">Kontrol başarısız</strong>
        <strong v-else class="block truncate text-sm">Hazır</strong>

        <span v-if="result" class="mt-1 block text-xs opacity-85">{{ result.message }}</span>
        <span v-else-if="error" class="mt-1 block text-xs opacity-85">{{ error }}</span>
        <span v-else class="mt-1 block text-xs opacity-85">{{ target }}:{{ port }}</span>
      </div>
    </div>

    <div v-if="result" class="grid gap-3 border-t border-current/10 pt-3 sm:grid-cols-3">
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Sertifikayı Veren Yetkili (CA)</span>
        <span class="block truncate text-sm font-medium">{{ result.issuer || '-' }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Geçerlilik</span>
        <span class="block font-mono text-sm font-medium">{{ formatDate(result.notBefore) }} - {{ formatDate(result.notAfter) }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Kalan Gün</span>
        <span class="block font-mono text-sm font-medium">{{ result.daysUntilExpiry }} gün</span>
      </div>
    </div>

    <div v-if="result" class="grid gap-3 border-t border-current/10 pt-3 sm:grid-cols-2">
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Seri Numarası</span>
        <span class="block truncate font-mono text-sm font-medium">{{ result.serialNumber || '-' }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">İmza Algoritması</span>
        <span class="block truncate text-sm font-medium">{{ result.signatureAlgorithm || '-' }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Parmak İzi (SHA-1)</span>
        <span class="block truncate font-mono text-sm font-medium">{{ result.fingerprintSha1 || '-' }}</span>
      </div>
      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Parmak İzi (MD5)</span>
        <span class="block truncate font-mono text-sm font-medium">{{ result.fingerprintMd5 || '-' }}</span>
      </div>
    </div>

    <div v-if="result" class="grid gap-2 border-t border-current/10 pt-3">
      <span class="block text-[11px] font-semibold uppercase tracking-label opacity-70">Sertifika Zinciri</span>
      <div class="flex flex-wrap gap-2">
        <span
          v-for="entry in result.chain"
          :key="entry.label"
          class="inline-flex items-center gap-1.5 rounded-sm border px-2 py-1 text-xs font-medium"
          :class="entry.found
            ? 'border-success/20 bg-success-bg text-success'
            : 'border-danger/20 bg-danger-bg text-danger'"
        >
          <component :is="entry.found ? CheckCircle2 : XCircle" :size="14" />
          {{ entry.label }}
        </span>
      </div>
    </div>
  </div>
</template>

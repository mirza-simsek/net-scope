<script setup lang="ts">
import { CheckCircle2, TriangleAlert } from '@lucide/vue'
import type { BuildPacketResponse } from '../../model/network'

defineProps<{
  error: string
  result: BuildPacketResponse | null
}>()
</script>

<template>
  <div v-if="result || error" class="mx-5 mb-5 grid gap-3">
    <div
      class="flex items-center gap-3 rounded-sm border px-4 py-3 text-sm"
      :class="error
        ? 'border-danger/20 bg-danger-bg text-danger shadow-[inset_3px_0_0_var(--color-danger)]'
        : 'border-success/20 bg-success-bg text-success shadow-[inset_3px_0_0_var(--color-success)]'"
    >
      <component :is="error ? TriangleAlert : CheckCircle2" class="shrink-0" :size="20" />
      <div class="min-w-0">
        <strong class="block truncate">{{ error ? 'Paket gönderilemedi' : 'Paket gönderildi' }}</strong>
        <span class="mt-0.5 block font-mono text-xs opacity-85">{{ error || result?.summary }}</span>
      </div>
    </div>

    <div v-if="result" class="grid gap-3 rounded-md border border-border bg-surface p-4">
      <div class="grid gap-3 sm:grid-cols-3">
        <div>
          <span class="block text-[11px] font-semibold uppercase tracking-label text-ink-secondary">Kaynak</span>
          <span class="block font-mono text-sm font-medium text-ink">{{ result.sourceIp }}:{{ result.sourcePort }}</span>
        </div>
        <div>
          <span class="block text-[11px] font-semibold uppercase tracking-label text-ink-secondary">Hedef MAC</span>
          <span class="block font-mono text-sm font-medium text-ink">
            {{ result.destinationMac }}
            <span v-if="result.viaGateway" class="text-ink-muted">(gateway üzerinden)</span>
          </span>
        </div>
        <div>
          <span class="block text-[11px] font-semibold uppercase tracking-label text-ink-secondary">Uzunluk</span>
          <span class="block font-mono text-sm font-medium text-ink">{{ result.length }} bayt</span>
        </div>
      </div>

      <div>
        <span class="block text-[11px] font-semibold uppercase tracking-label text-ink-secondary">Hex Dump</span>
        <pre class="mt-1.5 max-h-[400px] overflow-auto rounded-sm bg-subtle p-3 font-mono text-xs leading-relaxed text-ink">{{ result.hexDump }}</pre>
      </div>
    </div>
  </div>
</template>

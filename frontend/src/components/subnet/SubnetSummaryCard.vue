<script setup lang="ts">
import { CheckCircle2, Copy } from '@lucide/vue'
import type { SubnetResult } from '../../model/network'
import { formatNumber } from '../../services/subnet'

defineProps<{
  copied: boolean
  result: SubnetResult
}>()

defineEmits<{
  copy: []
}>()
</script>

<template>
  <div class="mx-5 mb-5 flex flex-wrap items-center gap-4 rounded-md border border-primary/20 bg-primary-subtle p-4">
    <div class="min-w-0">
      <span class="text-xs font-semibold uppercase tracking-label text-primary">Network</span>
      <strong class="mt-1 block break-words font-mono text-lg font-semibold text-ink">
        {{ result.network }}/{{ result.cidr }}
      </strong>
    </div>

    <div class="ml-auto flex flex-wrap justify-end gap-2">
      <span class="rounded-sm border border-primary/20 bg-surface px-2.5 py-1 text-xs font-semibold uppercase text-primary">
        {{ result.classLabel }}
      </span>
      <span class="rounded-sm border border-info/20 bg-surface px-2.5 py-1 text-xs font-semibold uppercase text-info">
        {{ result.ipType }}
      </span>
      <span class="rounded-sm border border-border bg-surface px-2.5 py-1 text-xs font-semibold uppercase text-ink-secondary">
        {{ formatNumber(result.totalAddresses) }} adres
      </span>
    </div>

    <button
      class="grid size-10 shrink-0 place-items-center rounded-sm border border-primary/20 bg-surface text-primary transition hover:bg-primary-pressed focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring"
      type="button"
      title="Network bilgisini kopyala"
      @click="$emit('copy')"
    >
      <CheckCircle2 v-if="copied" :size="17" />
      <Copy v-else :size="17" />
    </button>
  </div>
</template>

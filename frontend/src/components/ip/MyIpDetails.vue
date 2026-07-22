<script setup lang="ts">
import { CheckCircle2, Copy } from '@lucide/vue'
import { computed } from 'vue'
import type { MyIPResponse } from '../../model/network'

const props = defineProps<{
  copied: boolean
  error: string
  isLoading: boolean
  result: MyIPResponse | null
}>()

defineEmits<{
  copy: []
}>()

const ipType = computed(() => (props.result?.ip.includes(':') ? 'IPv6' : 'IPv4'))
</script>

<template>
  <div class="m-5">
    <div v-if="isLoading" class="rounded-md border border-border bg-subtle p-6 text-center text-sm text-ink-secondary">
      IP adresiniz tespit ediliyor...
    </div>

    <div v-else-if="error" class="rounded-sm border border-danger/20 bg-danger-bg px-4 py-3 text-sm text-danger shadow-[inset_3px_0_0_var(--color-danger)]">
      {{ error }}
    </div>

    <div v-else-if="result" class="flex flex-wrap items-center gap-4 rounded-md border border-primary/20 bg-primary-subtle p-4">
      <div class="min-w-0">
        <span class="text-xs font-semibold uppercase tracking-label text-primary">IP Adresiniz</span>
        <strong class="mt-1 block break-all font-mono text-lg font-semibold text-ink">{{ result.ip }}</strong>
        <span v-if="result.hostname" class="mt-1 block truncate text-sm text-ink-secondary">{{ result.hostname }}</span>
      </div>

      <div class="ml-auto flex flex-wrap justify-end gap-2">
        <span class="rounded-sm border border-info/20 bg-surface px-2.5 py-1 text-xs font-semibold uppercase text-info">
          {{ ipType }}
        </span>
      </div>

      <button
        class="grid size-10 shrink-0 place-items-center rounded-sm border border-primary/20 bg-surface text-primary transition hover:bg-primary-pressed focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring"
        type="button"
        title="IP adresini kopyala"
        @click="$emit('copy')"
      >
        <CheckCircle2 v-if="copied" :size="17" />
        <Copy v-else :size="17" />
      </button>
    </div>
  </div>
</template>

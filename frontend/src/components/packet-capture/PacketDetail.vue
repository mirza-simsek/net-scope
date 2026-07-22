<script setup lang="ts">
import { Layers } from '@lucide/vue'
import type { CapturedPacket } from '../../model/network'

defineProps<{
  packet: CapturedPacket | null
}>()
</script>

<template>
  <div class="max-h-[520px] overflow-auto rounded-md border border-border bg-surface p-4">
    <div v-if="!packet" class="flex h-full min-h-40 items-center justify-center text-center text-sm font-medium text-ink-secondary">
      İncelemek için listeden bir paket seçin
    </div>

    <div v-else class="grid gap-3">
      <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-label text-ink-secondary">
        <Layers :size="14" />
        Paket #{{ packet.number }} — Katman Ayrıntıları
      </div>

      <details
        v-for="(layer, index) in packet.layers"
        :key="`${layer.name}-${index}`"
        class="rounded-sm border border-border"
        open
      >
        <summary class="cursor-pointer select-none rounded-sm bg-subtle px-3 py-2 text-sm font-semibold text-ink">
          {{ layer.name }}
        </summary>

        <dl class="grid gap-1.5 px-3 py-2.5 text-xs">
          <div v-for="(value, key) in layer.details" :key="key" class="grid grid-cols-[minmax(90px,0.6fr)_minmax(0,1fr)] gap-2">
            <dt class="font-semibold text-ink-secondary">{{ key }}</dt>
            <dd class="break-all font-mono text-ink">{{ value }}</dd>
          </div>
        </dl>
      </details>
    </div>
  </div>
</template>

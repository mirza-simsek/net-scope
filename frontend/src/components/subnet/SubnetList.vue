<script setup lang="ts">
import type { SubnetResult } from '../../model/network'
import { formatNumber } from '../../services/subnet'

defineProps<{
  result: SubnetResult
}>()
</script>

<template>
  <div class="mx-5 mb-5 overflow-hidden rounded-md border border-border">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-border bg-subtle px-4 py-3">
      <h3 class="flex flex-wrap items-center gap-2 text-sm font-semibold text-ink">
        Subnets
        <span class="rounded-sm bg-surface px-2 py-1 font-mono text-xs font-semibold text-ink-secondary">
          /{{ result.cidr }} -> /{{ result.moveCidr }}
        </span>
      </h3>
      <span class="text-xs font-semibold text-ink-secondary">{{ result.moveTotal }} subnet</span>
    </div>

    <div class="grid gap-4 bg-surface p-4 md:grid-cols-2">
      <article
        v-for="(subnet, index) in result.moveSubnets"
        :key="`${subnet.network}-${subnet.cidr}`"
        class="rounded-md border border-border bg-surface p-4"
      >
        <div class="mb-3 flex items-center gap-2">
          <span class="rounded-sm bg-subtle px-2 py-1 font-mono text-xs font-semibold text-ink-secondary">
            #{{ index + 1 }}
          </span>
          <strong class="font-mono text-sm text-ink">{{ subnet.network }}/{{ subnet.cidr }}</strong>
        </div>

        <dl class="grid gap-2 text-sm">
          <div class="grid grid-cols-[90px_minmax(0,1fr)] gap-3">
            <dt class="font-semibold text-ink-secondary">Network:</dt>
            <dd class="font-mono font-semibold text-primary">{{ subnet.network }}/{{ subnet.cidr }}</dd>
          </div>
          <div class="grid grid-cols-[90px_minmax(0,1fr)] gap-3">
            <dt class="font-semibold text-ink-secondary">Broadcast:</dt>
            <dd class="font-mono text-ink">{{ subnet.broadcast }}</dd>
          </div>
          <div class="grid grid-cols-[90px_minmax(0,1fr)] gap-3">
            <dt class="font-semibold text-ink-secondary">HostMin:</dt>
            <dd class="font-mono text-ink">{{ subnet.firstUsable }}</dd>
          </div>
          <div class="grid grid-cols-[90px_minmax(0,1fr)] gap-3">
            <dt class="font-semibold text-ink-secondary">HostMax:</dt>
            <dd class="font-mono text-ink">{{ subnet.lastUsable }}</dd>
          </div>
          <div class="grid grid-cols-[90px_minmax(0,1fr)] gap-3">
            <dt class="font-semibold text-ink-secondary">Hosts:</dt>
            <dd class="font-mono text-ink">{{ formatNumber(subnet.usableHosts) }}</dd>
          </div>
        </dl>
      </article>
    </div>

    <div
      v-if="result.moveMode === 'subnet'"
      class="flex flex-wrap gap-6 border-t border-border bg-subtle px-4 py-3 text-sm"
    >
      <div>
        <span class="font-semibold text-ink-secondary">Subnets:</span>
        <strong class="ml-2 font-mono text-ink">{{ result.moveTotal }}</strong>
      </div>
      <div>
        <span class="font-semibold text-ink-secondary">Total Hosts:</span>
        <strong class="ml-2 font-mono text-ink">
          {{ formatNumber(result.moveTotal * (result.moveSubnets[0]?.usableHosts ?? 0)) }}
        </strong>
      </div>
    </div>
  </div>
</template>

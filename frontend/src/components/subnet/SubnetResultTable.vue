<script setup lang="ts">
import type { SubnetResult } from '../../model/network'
import { formatNumber } from '../../services/subnet'

defineProps<{
  result: SubnetResult
}>()
</script>

<template>
  <div class="overflow-x-auto px-5 pb-5">
    <table class="w-full min-w-[760px] border-collapse text-sm">
      <tbody>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">Address:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">{{ result.ipAddress }}</td>
          <td class="py-1 pr-4 font-mono text-xs text-ink-muted">{{ result.binary.address }}</td>
          <td />
        </tr>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">Netmask:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">
            {{ result.subnetMask }} = {{ result.cidr }}
          </td>
          <td class="py-1 pr-4 font-mono text-xs text-success">{{ result.binary.netmask }}</td>
          <td />
        </tr>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">Wildcard:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">{{ result.wildcardMask }}</td>
          <td class="py-1 pr-4 font-mono text-xs text-ink-muted">{{ result.binary.wildcard }}</td>
          <td />
        </tr>
        <tr>
          <td colspan="4" class="py-2">
            <div class="h-px bg-border" />
          </td>
        </tr>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">Network:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">
            {{ result.network }}/{{ result.cidr }}
          </td>
          <td class="py-1 pr-4 font-mono text-xs text-ink-muted">{{ result.binary.network }}</td>
          <td class="py-1 text-xs font-semibold text-info">({{ result.classLabel }})</td>
        </tr>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">Broadcast:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">{{ result.broadcast }}</td>
          <td class="py-1 pr-4 font-mono text-xs text-ink-muted">{{ result.binary.broadcast }}</td>
          <td />
        </tr>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">HostMin:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">{{ result.firstUsable }}</td>
          <td class="py-1 pr-4 font-mono text-xs text-ink-muted">{{ result.binary.firstUsable }}</td>
          <td />
        </tr>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">HostMax:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">{{ result.lastUsable }}</td>
          <td class="py-1 pr-4 font-mono text-xs text-ink-muted">{{ result.binary.lastUsable }}</td>
          <td />
        </tr>
        <tr class="align-top">
          <td class="w-28 py-1 pr-4 font-semibold text-ink-secondary">Hosts/Net:</td>
          <td class="min-w-44 py-1 pr-6 font-mono font-semibold text-primary">
            {{ formatNumber(result.usableHosts) }}
          </td>
          <td />
          <td class="py-1 text-xs font-semibold text-success">({{ result.scopeLabel }})</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

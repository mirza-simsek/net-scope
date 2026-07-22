<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import type { CapturedPacket } from '../../model/network'

const props = defineProps<{
  packets: CapturedPacket[]
  selectedNumber: number | null
}>()

const emit = defineEmits<{
  select: [number: number]
}>()

const scrollContainer = ref<HTMLDivElement | null>(null)
const isNearBottom = ref(true)

function handleScroll() {
  const el = scrollContainer.value
  if (!el) {
    return
  }

  isNearBottom.value = el.scrollHeight - el.scrollTop - el.clientHeight < 48
}

watch(() => props.packets.length, async () => {
  if (!isNearBottom.value) {
    return
  }

  await nextTick()
  const el = scrollContainer.value
  if (el) {
    el.scrollTop = el.scrollHeight
  }
})

const protocolBadgeClass: Record<string, string> = {
  ARP: 'bg-info-bg text-info',
  ICMPv4: 'bg-warning-bg text-warning',
  ICMPv6: 'bg-warning-bg text-warning',
  TCP: 'bg-primary-subtle text-primary',
  UDP: 'bg-success-bg text-success',
}

function badgeClass(protocol: string) {
  return protocolBadgeClass[protocol] ?? 'bg-subtle text-ink-secondary'
}

function formatTime(value: string) {
  const date = new Date(value)
  const base = new Intl.DateTimeFormat('tr-TR', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).format(date)
  const milliseconds = String(date.getMilliseconds()).padStart(3, '0')

  return `${base}.${milliseconds}`
}
</script>

<template>
  <div
    ref="scrollContainer"
    class="max-h-[520px] overflow-auto rounded-md border border-border"
    @scroll="handleScroll"
  >
    <table class="w-full min-w-[640px] text-left text-sm">
      <thead class="sticky top-0 border-b border-border bg-subtle text-xs font-semibold uppercase tracking-table text-ink-muted">
        <tr>
          <th class="px-3 py-2.5 text-right">No</th>
          <th class="px-3 py-2.5">Zaman</th>
          <th class="px-3 py-2.5">Kaynak</th>
          <th class="px-3 py-2.5">Hedef</th>
          <th class="px-3 py-2.5">Protokol</th>
          <th class="px-3 py-2.5 text-right">Uzunluk</th>
          <th class="min-w-56 px-3 py-2.5">Bilgi</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-border bg-surface">
        <tr v-if="packets.length === 0">
          <td colspan="7" class="px-3 py-8 text-center text-sm font-medium text-ink-secondary">
            Henüz paket yakalanmadı
          </td>
        </tr>

        <tr
          v-for="packet in packets"
          :key="packet.number"
          class="cursor-pointer text-ink-secondary transition-colors hover:bg-subtle"
          :class="selectedNumber === packet.number ? 'bg-primary-subtle' : ''"
          @click="emit('select', packet.number)"
        >
          <td class="px-3 py-2 text-right font-mono text-xs text-ink-muted">{{ packet.number }}</td>
          <td class="px-3 py-2 font-mono text-xs">{{ formatTime(packet.timestamp) }}</td>
          <td class="px-3 py-2 font-mono text-xs">
            {{ packet.sourceIp }}{{ packet.sourcePort ? `:${packet.sourcePort}` : '' }}
          </td>
          <td class="px-3 py-2 font-mono text-xs">
            {{ packet.destinationIp }}{{ packet.destinationPort ? `:${packet.destinationPort}` : '' }}
          </td>
          <td class="px-3 py-2">
            <span class="inline-flex items-center rounded-sm px-2 py-0.5 text-xs font-semibold" :class="badgeClass(packet.protocol)">
              {{ packet.protocol }}
            </span>
          </td>
          <td class="px-3 py-2 text-right font-mono text-xs">{{ packet.length }}</td>
          <td class="max-w-72 truncate px-3 py-2 font-mono text-xs" :title="packet.info">{{ packet.info }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

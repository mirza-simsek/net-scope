<script setup lang="ts">
import { CheckCircle2, Clock3, Network, Power, RadioTower, RefreshCw, TriangleAlert } from '@lucide/vue'
import { computed } from 'vue'
import type { NetworkScanDevice } from '../../model/network'

const props = defineProps<{
  activeCount: number
  devices: NetworkScanDevice[]
  durationMs: number
  isScanning: boolean
  scannedCount: number
}>()

const emit = defineEmits<{
  viewOpenPorts: [target: string]
  wake: [device: NetworkScanDevice]
}>()

interface IpRange {
  count: number
  end: string
  start: string
}

const activeDevices = computed(() => props.devices.filter((device) => device.status === 'active'))
const inactiveCount = computed(() => Math.max(props.devices.length - activeDevices.value.length, 0))
const inactiveRanges = computed(() => buildInactiveRanges(props.devices))
const visibleInactiveRanges = computed(() => inactiveRanges.value.slice(0, 8))
const hiddenInactiveRangeCount = computed(() => Math.max(inactiveRanges.value.length - visibleInactiveRanges.value.length, 0))

function formatStatus(status: NetworkScanDevice['status']) {
  const labels: Record<NetworkScanDevice['status'], string> = {
    active: 'Aktif',
    error: 'Hata',
    no_response: 'Cevap yok',
  }

  return labels[status]
}

function statusBadgeClass(status: NetworkScanDevice['status']) {
  const classes: Record<NetworkScanDevice['status'], string> = {
    active: 'bg-success-bg text-success',
    error: 'bg-danger-bg text-danger',
    no_response: 'bg-warning-bg text-warning',
  }

  return classes[status]
}

function formatMessage(message: string) {
  const labels: Record<string, string> = {
    'no ping reply': 'Ping yanıtı yok',
    'ping command is not available': 'Ping komutu bulunamadı',
    'ping reply received': 'Ping yanıtı alındı',
    'ping timed out': 'Ping zaman aşımına uğradı',
  }

  return labels[message] ?? message
}

function buildInactiveRanges(devices: NetworkScanDevice[]): IpRange[] {
  const ranges: IpRange[] = []
  let current: IpRange | null = null
  let previousNumber: number | null = null

  for (const device of devices) {
    if (device.status === 'active') {
      continue
    }

    const ipNumber = ipToNumber(device.ip)
    if (ipNumber === null) {
      ranges.push({ count: 1, start: device.ip, end: device.ip })
      current = null
      previousNumber = null
      continue
    }

    if (current && previousNumber !== null && ipNumber === previousNumber + 1) {
      current.end = device.ip
      current.count += 1
    } else {
      current = { count: 1, start: device.ip, end: device.ip }
      ranges.push(current)
    }

    previousNumber = ipNumber
  }

  return ranges
}

function ipToNumber(ip: string): number | null {
  const parts = ip.split('.').map(Number)
  if (parts.length !== 4 || parts.some((part) => !Number.isInteger(part) || part < 0 || part > 255)) {
    return null
  }

  return (((parts[0] * 256 + parts[1]) * 256 + parts[2]) * 256 + parts[3]) >>> 0
}
</script>

<template>
  <div class="grid gap-4 px-5 pb-5">
    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <div class="rounded-md border border-border bg-surface p-4">
        <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-label text-ink-secondary">
          <Network :size="15" />
          Taranan
        </div>
        <strong class="mt-2 block font-mono text-metric text-ink">{{ scannedCount }}</strong>
      </div>

      <div class="rounded-md border border-success/20 bg-success-bg p-4">
        <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-label text-success">
          <CheckCircle2 :size="15" />
          Aktif
        </div>
        <strong class="mt-2 block font-mono text-metric text-success">{{ activeCount }}</strong>
      </div>

      <div class="rounded-md border border-warning/20 bg-warning-bg p-4">
        <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-label text-warning">
          <TriangleAlert :size="15" />
          Kapalı / Cevap Yok
        </div>
        <strong class="mt-2 block font-mono text-metric text-warning">{{ inactiveCount }}</strong>
      </div>

      <div class="rounded-md border border-border bg-surface p-4">
        <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-label text-ink-secondary">
          <Clock3 :size="15" />
          Süre
        </div>
        <strong class="mt-2 block font-mono text-metric text-ink">
          {{ durationMs }} <span class="text-sm font-medium text-ink-muted">ms</span>
        </strong>
      </div>
    </div>

    <div class="overflow-x-auto rounded-md border border-border">
      <table class="w-full min-w-[920px] text-left text-sm">
        <thead class="border-b border-border bg-subtle text-xs font-semibold uppercase tracking-table text-ink-muted">
          <tr>
            <th class="px-4 py-3">IP</th>
            <th class="px-4 py-3">Durum</th>
            <th class="px-4 py-3">Cihaz Adı</th>
            <th class="px-4 py-3">Üretici</th>
            <th class="px-4 py-3">MAC</th>
            <th class="px-4 py-3">Aksiyonlar</th>
            <th class="px-4 py-3 text-right">Gecikme</th>
            <th class="min-w-44 px-4 py-3">Mesaj</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border bg-surface">
          <tr v-if="isScanning">
            <td colspan="8" class="px-4 py-8 text-center text-sm font-medium text-ink-secondary">
              <span class="inline-flex items-center gap-2">
                <RefreshCw class="animate-spin text-primary" :size="16" />
                Tarama çalışıyor
              </span>
            </td>
          </tr>

          <tr v-else-if="devices.length === 0">
            <td colspan="8" class="px-4 py-8 text-center text-sm font-medium text-ink-secondary">
              Henüz sonuç yok
            </td>
          </tr>

          <tr v-else-if="activeDevices.length === 0">
            <td colspan="8" class="px-4 py-8 text-center text-sm font-medium text-ink-secondary">
              Aktif cihaz bulunamadı
            </td>
          </tr>

          <tr
            v-for="device in activeDevices"
            :key="device.ip"
            class="text-ink-secondary transition-colors hover:bg-subtle"
          >
            <td class="px-4 py-3 font-mono font-semibold text-ink">{{ device.ip }}</td>
            <td class="px-4 py-3">
              <span
                class="inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-xs font-semibold"
                :class="statusBadgeClass(device.status)"
              >
                <span class="size-1.5 rounded-full bg-current" />
                {{ formatStatus(device.status) }}
              </span>
            </td>
            <td class="px-4 py-3">{{ device.hostname || '-' }}</td>
            <td class="px-4 py-3">{{ device.vendor || '-' }}</td>
            <td class="px-4 py-3 font-mono text-xs">{{ device.macAddress || '-' }}</td>
            <td class="px-4 py-3">
              <div class="flex flex-wrap gap-1.5">
                <button
                  type="button"
                  class="inline-flex min-h-8 items-center gap-1 rounded-sm border border-border bg-surface px-2 text-xs font-semibold text-ink-secondary transition hover:border-primary/30 hover:bg-primary-subtle hover:text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring"
                  title="Bu IP'nin açık portlarını Açık Portlar sekmesinde göster"
                  @click="emit('viewOpenPorts', device.ip)"
                >
                  <RadioTower :size="13" />
                  Port
                </button>

                <button
                  v-if="device.macAddress"
                  type="button"
                  class="inline-flex min-h-8 items-center gap-1 rounded-sm border border-border bg-surface px-2 text-xs font-semibold text-ink-secondary transition hover:border-primary/30 hover:bg-primary-subtle hover:text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring"
                  title="Wake-on-LAN paketi gönder"
                  @click="emit('wake', device)"
                >
                  <Power :size="13" />
                  Uyandır
                </button>
              </div>
            </td>
            <td class="px-4 py-3 text-right font-mono">{{ device.latencyMs === null ? '-' : `${device.latencyMs} ms` }}</td>
            <td class="max-w-56 whitespace-normal break-words px-4 py-3 leading-5">
              {{ device.message ? formatMessage(device.message) : '-' }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div
      v-if="!isScanning && inactiveRanges.length > 0"
      class="rounded-sm border border-warning/20 bg-warning-bg px-4 py-3 text-sm text-ink-secondary shadow-[inset_3px_0_0_var(--color-warning)]"
    >
      <div class="flex items-center gap-2 font-semibold text-warning">
        <TriangleAlert :size="16" />
        Açık olmayan IP aralıkları
      </div>

      <div class="mt-3 flex flex-wrap gap-2">
        <span
          v-for="range in visibleInactiveRanges"
          :key="`${range.start}-${range.end}`"
          class="rounded-sm border border-warning/20 bg-surface px-2.5 py-1 font-mono text-xs font-semibold text-ink-secondary"
        >
          {{ range.start === range.end ? range.start : `${range.start} - ${range.end}` }}
          <span class="font-sans font-medium text-ink-muted">kapalı görünüyor</span>
        </span>

        <span
          v-if="hiddenInactiveRangeCount > 0"
          class="rounded-sm border border-warning/20 bg-surface px-2.5 py-1 text-xs font-semibold text-ink-secondary"
        >
          +{{ hiddenInactiveRangeCount }} aralık daha
        </span>
      </div>
    </div>
  </div>
</template>

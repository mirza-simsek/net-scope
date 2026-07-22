<script setup lang="ts">
import { CheckCircle2, Clock3, Copy, ExternalLink, Network, RadioTower, TriangleAlert } from '@lucide/vue'
import { computed, nextTick, ref, watch } from 'vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { NetworkOpenPort, NetworkScanDevice } from '../model/network'
import { useNetworkScanStore } from '../store/network-scan'
import { portAction } from '../utils/network-device-actions'

interface OpenPortRow {
  device: NetworkScanDevice
  port: NetworkOpenPort
}

const {
  activeCount,
  durationMs,
  hasScanResult,
  openPortDevices,
  scannedAt,
  scannedCount,
  selectedIp,
} = useNetworkScanStore()

const copiedActionKey = ref('')
const rowRefs = ref(new Map<string, HTMLTableRowElement[]>())

const openPortRows = computed<OpenPortRow[]>(() =>
  openPortDevices.value.flatMap((device) => device.openPorts.map((port) => ({ device, port }))),
)
const openPortCount = computed(() =>
  openPortDevices.value.reduce((total, device) => total + device.openPorts.length, 0),
)
const uniqueServiceCount = computed(() => {
  const services = new Set(openPortDevices.value.map((device) => device.openPorts.map((port) => port.service)).flat())
  return services.size
})
const formattedScannedAt = computed(() => {
  if (!scannedAt.value) {
    return '-'
  }

  return new Intl.DateTimeFormat('tr-TR', {
    dateStyle: 'short',
    timeStyle: 'medium',
  }).format(new Date(scannedAt.value))
})

function setRowRef(ip: string, el: Element | null) {
  const existing = rowRefs.value.get(ip) ?? []
  const filtered = existing.filter((row) => row !== el)

  if (el) {
    filtered.push(el as HTMLTableRowElement)
  }

  rowRefs.value.set(ip, filtered)
}

watch(selectedIp, (ip) => {
  if (!ip) {
    return
  }

  nextTick(() => {
    rowRefs.value.get(ip)?.[0]?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  })
}, { immediate: true })

function openURL(url: string) {
  window.open(url, '_blank', 'noopener,noreferrer')
}

async function copyCommand(key: string, command: string) {
  await navigator.clipboard.writeText(command)
  copiedActionKey.value = key

  window.setTimeout(() => {
    if (copiedActionKey.value === key) {
      copiedActionKey.value = ''
    }
  }, 1400)
}
</script>

<template>
  <ToolCard eyebrow="Ağ servisleri" title="Açık Portlar" :icon="RadioTower">
    <div class="grid gap-4 p-5">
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
            Aktif Cihaz
          </div>
          <strong class="mt-2 block font-mono text-metric text-success">{{ activeCount }}</strong>
        </div>

        <div class="rounded-md border border-primary/20 bg-primary-subtle p-4">
          <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-label text-primary">
            <RadioTower :size="15" />
            Açık Port
          </div>
          <strong class="mt-2 block font-mono text-metric text-primary">{{ openPortCount }}</strong>
        </div>

        <div class="rounded-md border border-border bg-surface p-4">
          <div class="flex items-center gap-2 text-xs font-semibold uppercase tracking-label text-ink-secondary">
            <Clock3 :size="15" />
            Son Tarama
          </div>
          <strong class="mt-2 block truncate text-sm font-semibold text-ink">{{ formattedScannedAt }}</strong>
          <span class="mt-1 block font-mono text-xs text-ink-muted">{{ durationMs }} ms</span>
        </div>
      </div>

      <div
        v-if="!hasScanResult"
        class="grid place-items-center gap-2 rounded-md border border-border bg-surface px-6 py-12 text-center text-sm"
      >
        <TriangleAlert class="text-warning" :size="24" />
        <p class="font-semibold text-ink">Henüz ağ taraması yok</p>
        <p class="max-w-2xl text-ink-secondary">
          Açık portları görmek için önce Ağ Tarama > Tara ya da Kendi Ağımı Tara işlemini çalıştır.
        </p>
      </div>

      <div
        v-else-if="openPortDevices.length === 0"
        class="grid place-items-center gap-2 rounded-md border border-border bg-surface px-6 py-12 text-center text-sm"
      >
        <TriangleAlert class="text-warning" :size="24" />
        <p class="font-semibold text-ink">Son taramada açık port bulunamadı</p>
        <p class="max-w-2xl text-ink-secondary">
          Bu sonuç cihazların tamamen kapalı olduğu anlamına gelmeyebilir; sadece taradığımız yaygın portlarda yanıt alınmadı.
        </p>
      </div>

      <div v-else class="overflow-x-auto rounded-md border border-border">
        <table class="w-full min-w-[960px] text-left text-sm">
          <thead class="border-b border-border bg-subtle text-xs font-semibold uppercase tracking-table text-ink-muted">
            <tr>
              <th class="px-4 py-3">IP</th>
              <th class="px-4 py-3">Cihaz Adı</th>
              <th class="px-4 py-3">Üretici</th>
              <th class="px-4 py-3">MAC</th>
              <th class="px-4 py-3">Port</th>
              <th class="px-4 py-3">Servis</th>
              <th class="px-4 py-3">Aksiyon</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border bg-surface">
            <tr
              v-for="row in openPortRows"
              :key="`${row.device.ip}-${row.port.port}`"
              :ref="(el) => setRowRef(row.device.ip, el as Element | null)"
              class="text-ink-secondary transition-colors hover:bg-subtle"
              :class="row.device.ip === selectedIp ? 'bg-primary-subtle ring-1 ring-inset ring-primary/30' : ''"
            >
              <td class="px-4 py-3 font-mono font-semibold text-ink">{{ row.device.ip }}</td>
              <td class="px-4 py-3">{{ row.device.hostname || '-' }}</td>
              <td class="px-4 py-3">{{ row.device.vendor || '-' }}</td>
              <td class="px-4 py-3 font-mono text-xs">{{ row.device.macAddress || '-' }}</td>
              <td class="px-4 py-3 font-mono font-semibold">{{ row.port.port }}</td>
              <td class="px-4 py-3">{{ row.port.service }}</td>
              <td class="px-4 py-3">
                <button
                  v-if="portAction(row.device.ip, row.port)?.kind === 'web'"
                  type="button"
                  class="inline-flex min-h-8 items-center gap-1 rounded-sm border border-border bg-surface px-2 text-xs font-semibold text-ink-secondary transition hover:border-primary/30 hover:bg-primary-subtle hover:text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring"
                  :title="portAction(row.device.ip, row.port)?.value"
                  @click="openURL(portAction(row.device.ip, row.port)!.value)"
                >
                  <ExternalLink :size="13" />
                  {{ portAction(row.device.ip, row.port)?.label }}
                </button>

                <button
                  v-else-if="portAction(row.device.ip, row.port)?.kind === 'command'"
                  type="button"
                  class="inline-flex min-h-8 items-center gap-1 rounded-sm border border-border bg-surface px-2 text-xs font-semibold text-ink-secondary transition hover:border-primary/30 hover:bg-primary-subtle hover:text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring"
                  :title="`${portAction(row.device.ip, row.port)?.label} komutunu kopyala`"
                  @click="copyCommand(`${row.device.ip}-${row.port.port}`, portAction(row.device.ip, row.port)!.value)"
                >
                  <Copy :size="13" />
                  {{ copiedActionKey === `${row.device.ip}-${row.port.port}` ? 'Kopyalandı' : portAction(row.device.ip, row.port)?.label }}
                </button>

                <span v-else class="text-ink-muted">-</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div
        v-if="hasScanResult && openPortDevices.length > 0"
        class="rounded-sm border border-border bg-subtle p-4 text-sm text-ink-secondary"
      >
        <strong class="text-ink">{{ uniqueServiceCount }}</strong>
        farklı servis etiketi bulundu. Liste, son ağ taramasında aktif çıkan cihazların yaygın port kontrollerinden üretilir.
      </div>
    </div>
  </ToolCard>
</template>

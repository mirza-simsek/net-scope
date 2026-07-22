<script setup lang="ts">
import { Download, Network, TriangleAlert, Wifi } from '@lucide/vue'
import { reactive, ref } from 'vue'
import NetworkScanForm from '../components/network/NetworkScanForm.vue'
import NetworkScanResults from '../components/network/NetworkScanResults.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { LocalNetworkResponse, NetworkScanDevice, NetworkScanFormState, NetworkScanResponse } from '../model/network'
import { getLocalNetwork, scanNetwork, wakeOnLAN } from '../services/network-scanner'
import { useNetworkScanStore } from '../store/network-scan'

const emit = defineEmits<{
  viewOpenPorts: [target: string]
}>()

let scanState = reactive<NetworkScanFormState>({
  range: '192.168.1.1-254',
  timeoutMs: 1000,
})

const isScanning = ref(false)
const isFindingLocalNetwork = ref(false)
const scanError = ref('')
const actionMessage = ref('')
const localNetwork = ref<LocalNetworkResponse | null>(null)
const {
  activeCount,
  clearScanResult,
  devices,
  durationMs,
  scannedCount,
  setScanResult,
} = useNetworkScanStore()

async function runScan() {
  actionMessage.value = ''
  await runNetworkScan({
    range: scanState.range,
    timeoutMs: Number(scanState.timeoutMs),
  })
}

async function scanLocalNetwork() {
  scanError.value = ''
  actionMessage.value = ''
  isFindingLocalNetwork.value = true

  try {
    const detectedNetwork = await getLocalNetwork()
    localNetwork.value = detectedNetwork
    scanState.range = `${detectedNetwork.startIp}-${detectedNetwork.endIp}`
    await runNetworkScan({
      range: scanState.range,
      timeoutMs: Number(scanState.timeoutMs),
    })
  } catch (error) {
    scanError.value = error instanceof Error ? error.message : 'Yerel ağ taraması başarısız oldu'
  } finally {
    isFindingLocalNetwork.value = false
  }
}

async function runNetworkScan(input: NetworkScanFormState) {
  scanError.value = ''
  isScanning.value = true
  clearScanResult()

  try {
    const result = await scanNetwork(input)
    setScanResult(result)
  } catch (error) {
    scanError.value = error instanceof Error ? error.message : 'Ağ taraması başarısız oldu'
  } finally {
    isScanning.value = false
  }
}

async function wakeDevice(device: Pick<NetworkScanDevice, 'ip' | 'macAddress'>) {
  scanError.value = ''
  actionMessage.value = ''

  try {
    const result = await wakeOnLAN({
      macAddress: device.macAddress,
      broadcastIp: localNetwork.value?.broadcast ?? '255.255.255.255',
      port: 9,
    })
    actionMessage.value = `${device.ip} için Wake-on-LAN paketi gönderildi (${result.macAddress})`
  } catch (error) {
    scanError.value = error instanceof Error ? error.message : 'Wake-on-LAN paketi gönderilemedi'
  }
}

function exportCSV() {
  if (devices.value.length === 0) {
    return
  }

  const rows = [
    ['IP', 'Durum', 'Cihaz Adı', 'Üretici', 'MAC', 'Açık Portlar', 'Gecikme (ms)', 'Mesaj'],
    ...devices.value.map((device) => [
      device.ip,
      formatDeviceStatus(device.status),
      device.hostname || '',
      device.vendor || '',
      device.macAddress || '',
      device.openPorts?.map((port) => `${port.port} ${port.service}`).join('; ') ?? '',
      device.latencyMs === null ? '' : String(device.latencyMs),
      device.message || '',
    ]),
  ]

  const csv = rows.map((row) => row.map(escapeCSVValue).join(',')).join('\n')
  const blob = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')

  link.href = url
  link.download = `netscope-ag-tarama-${new Date().toISOString().slice(0, 19).replace(/:/g, '-')}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

function escapeCSVValue(value: string) {
  const escaped = value.replace(/"/g, '""')
  return `"${escaped}"`
}

function formatDeviceStatus(status: NetworkScanResponse['devices'][number]['status']) {
  const labels: Record<NetworkScanResponse['devices'][number]['status'], string> = {
    active: 'Aktif',
    error: 'Hata',
    no_response: 'Cevap yok',
  }

  return labels[status]
}
</script>

<template>
  <ToolCard eyebrow="Ağ" title="Ağ Tarama" :icon="Network">
    <template #actions>
      <button
        type="button"
        class="inline-flex min-h-9 items-center gap-2 rounded-sm px-3 text-xs font-semibold text-ink-secondary transition enabled:hover:bg-subtle enabled:hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring disabled:text-ink-muted"
        :disabled="devices.length === 0 || isScanning"
        title="Tarama sonucunu CSV olarak indir"
        @click="exportCSV"
      >
        <Download :size="15" />
        CSV
      </button>
    </template>

    <NetworkScanForm
      v-model:form="scanState"
      :is-finding-local-network="isFindingLocalNetwork"
      :is-scanning="isScanning"
      @scan-local="scanLocalNetwork"
      @submit="runScan"
    />

    <div
      v-if="localNetwork"
      class="mx-5 mb-5 flex flex-wrap items-center gap-3 rounded-sm border border-info/20 bg-info-bg px-4 py-3 text-sm text-ink-secondary"
    >
      <Wifi class="shrink-0 text-info" :size="18" />
      <span class="font-semibold text-info">{{ localNetwork.interfaceName }}</span>
      <span class="font-mono">{{ localNetwork.ip }}/{{ localNetwork.cidr }}</span>
      <span class="font-mono">{{ localNetwork.startIp }} - {{ localNetwork.endIp }}</span>
      <span v-if="localNetwork.limited" class="rounded-sm bg-surface px-2 py-1 text-xs font-semibold text-warning">
        güvenli aralık
      </span>
    </div>

    <p
      v-if="scanError"
      class="mx-5 mb-5 flex items-center gap-2 rounded-sm border border-danger/20 bg-danger-bg px-4 py-3 text-sm font-semibold text-danger shadow-[inset_3px_0_0_var(--color-danger)]"
    >
      <TriangleAlert :size="17" />
      {{ scanError }}
    </p>

    <p
      v-if="actionMessage"
      class="mx-5 mb-5 flex items-center gap-2 rounded-sm border border-success/20 bg-success-bg px-4 py-3 text-sm font-semibold text-success shadow-[inset_3px_0_0_var(--color-success)]"
    >
      {{ actionMessage }}
    </p>

    <NetworkScanResults
      :active-count="activeCount"
      :devices="devices"
      :duration-ms="durationMs"
      :is-scanning="isScanning"
      :scanned-count="scannedCount"
      @view-open-ports="emit('viewOpenPorts', $event)"
      @wake="wakeDevice"
    />
  </ToolCard>
</template>

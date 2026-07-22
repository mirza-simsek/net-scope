import { computed, ref } from 'vue'
import type { NetworkScanResponse } from '../model/network'

const scannedCount = ref(0)
const activeCount = ref(0)
const durationMs = ref(0)
const scannedAt = ref('')
const devices = ref<NetworkScanResponse['devices']>([])
const selectedIp = ref('')

const hasScanResult = computed(() => scannedCount.value > 0 || devices.value.length > 0)
const openPortDevices = computed(() =>
  devices.value.filter((device) => device.status === 'active' && device.openPorts.length > 0),
)

function setSelectedIp(ip: string) {
  selectedIp.value = ip
}

function setScanResult(result: NetworkScanResponse) {
  scannedCount.value = result.scannedCount
  activeCount.value = result.activeCount
  durationMs.value = result.durationMs
  scannedAt.value = result.scannedAt
  devices.value = result.devices
}

function clearScanResult() {
  scannedCount.value = 0
  activeCount.value = 0
  durationMs.value = 0
  scannedAt.value = ''
  devices.value = []
}

export function useNetworkScanStore() {
  return {
    activeCount,
    clearScanResult,
    devices,
    durationMs,
    hasScanResult,
    openPortDevices,
    scannedAt,
    scannedCount,
    selectedIp,
    setScanResult,
    setSelectedIp,
  }
}

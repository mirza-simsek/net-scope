import { computed, ref } from 'vue'
import type { CapturedPacket } from '../model/network'

const packets = ref<CapturedPacket[]>([])
const selectedPacketNumber = ref<number | null>(null)
const isCapturing = ref(false)
const captureError = ref('')

const selectedPacket = computed(() =>
  packets.value.find((packet) => packet.number === selectedPacketNumber.value) ?? null,
)

function addPacket(packet: CapturedPacket) {
  packets.value.push(packet)
}

function selectPacket(number: number) {
  selectedPacketNumber.value = number
}

function clearCapture() {
  packets.value = []
  selectedPacketNumber.value = null
  captureError.value = ''
}

function setCapturing(value: boolean) {
  isCapturing.value = value
}

function setCaptureError(message: string) {
  captureError.value = message
}

export function usePacketCaptureStore() {
  return {
    addPacket,
    captureError,
    clearCapture,
    isCapturing,
    packets,
    selectedPacket,
    selectPacket,
    setCaptureError,
    setCapturing,
  }
}

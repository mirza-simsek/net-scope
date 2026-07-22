<script setup lang="ts">
import { Radar, TriangleAlert } from '@lucide/vue'
import { onBeforeUnmount, reactive, ref } from 'vue'
import PacketCaptureForm from '../components/packet-capture/PacketCaptureForm.vue'
import PacketDetail from '../components/packet-capture/PacketDetail.vue'
import PacketList from '../components/packet-capture/PacketList.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { PacketCaptureFormState, PacketCaptureInterface, PacketCaptureMessage } from '../model/network'
import { getPacketCaptureInterfaces, openPacketCaptureSocket } from '../services/packet-capture'
import { usePacketCaptureStore } from '../store/packet-capture'

const form = reactive<PacketCaptureFormState>({
  interfaceName: '',
  filter: '',
  maxPackets: 200,
})

const interfaces = ref<PacketCaptureInterface[]>([])
const isLoadingInterfaces = ref(false)
const loadError = ref('')

let socket: WebSocket | null = null

const {
  addPacket,
  captureError,
  clearCapture,
  isCapturing,
  packets,
  selectedPacket,
  selectPacket,
  setCaptureError,
  setCapturing,
} = usePacketCaptureStore()

async function loadInterfaces() {
  isLoadingInterfaces.value = true
  loadError.value = ''

  try {
    const result = await getPacketCaptureInterfaces()
    interfaces.value = result.interfaces
    if (!form.interfaceName && interfaces.value.length > 0) {
      form.interfaceName = interfaces.value[0].name
    }
  } catch (error) {
    loadError.value = error instanceof Error ? error.message : 'Ağ arayüzleri listelenemedi'
  } finally {
    isLoadingInterfaces.value = false
  }
}

function startCapture() {
  if (!form.interfaceName || isCapturing.value) {
    return
  }

  clearCapture()
  setCapturing(true)

  socket = openPacketCaptureSocket({
    interfaceName: form.interfaceName,
    filter: form.filter,
    maxPackets: form.maxPackets,
  })

  socket.onmessage = (event) => {
    const message: PacketCaptureMessage = JSON.parse(event.data)

    if (message.type === 'packet' && message.packet) {
      addPacket(message.packet)
    } else if (message.type === 'error') {
      setCaptureError(message.message ?? 'Yakalama sırasında hata oluştu')
      setCapturing(false)
    } else if (message.type === 'done') {
      setCapturing(false)
    }
  }

  socket.onerror = () => {
    setCaptureError('WebSocket bağlantısında hata oluştu')
    setCapturing(false)
  }

  socket.onclose = () => {
    setCapturing(false)
  }
}

function stopCapture() {
  socket?.close()
  socket = null
  setCapturing(false)
}

onBeforeUnmount(() => {
  socket?.close()
})

loadInterfaces()
</script>

<template>
  <ToolCard eyebrow="Ağ" title="Paket Yakalama" :icon="Radar">
    <PacketCaptureForm
      v-model:form="form"
      :interfaces="interfaces"
      :is-capturing="isCapturing"
      :is-loading-interfaces="isLoadingInterfaces"
      @refresh-interfaces="loadInterfaces"
      @start="startCapture"
      @stop="stopCapture"
    />

    <p
      v-if="loadError || captureError"
      class="mx-5 mb-5 flex items-center gap-2 rounded-sm border border-danger/20 bg-danger-bg px-4 py-3 text-sm font-semibold text-danger shadow-[inset_3px_0_0_var(--color-danger)]"
    >
      <TriangleAlert :size="17" />
      {{ loadError || captureError }}
    </p>

    <div class="grid gap-4 px-5 pb-5 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]">
      <PacketList
        :packets="packets"
        :selected-number="selectedPacket?.number ?? null"
        @select="selectPacket"
      />
      <PacketDetail :packet="selectedPacket" />
    </div>
  </ToolCard>
</template>

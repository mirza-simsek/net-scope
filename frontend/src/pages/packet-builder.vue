<script setup lang="ts">
import { Hammer } from '@lucide/vue'
import { reactive, ref } from 'vue'
import PacketBuilderForm from '../components/packet-builder/PacketBuilderForm.vue'
import PacketBuilderResult from '../components/packet-builder/PacketBuilderResult.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { BuildPacketResponse, PacketBuilderFormState, PacketBuilderInterface } from '../model/network'
import { buildAndSendPacket, getPacketBuilderInterfaces, resolveDestinationMac } from '../services/packet-builder'

const form = reactive<PacketBuilderFormState>({
  interfaceName: '',
  protocol: 'udp',
  destinationIp: '',
  destinationPort: null,
  payload: '',
  flags: { syn: false, ack: false, fin: false, rst: false, psh: false },
  sourcePort: null,
  destinationMac: '',
})

const interfaces = ref<PacketBuilderInterface[]>([])
const isLoadingInterfaces = ref(false)
const isResolvingMac = ref(false)
const isSending = ref(false)
const resolvedMac = ref<string | null>(null)
const result = ref<BuildPacketResponse | null>(null)
const errorMsg = ref('')

async function loadInterfaces() {
  isLoadingInterfaces.value = true
  errorMsg.value = ''

  try {
    const response = await getPacketBuilderInterfaces()
    interfaces.value = response.interfaces
    if (!form.interfaceName && interfaces.value.length > 0) {
      form.interfaceName = interfaces.value[0].name
    }
  } catch (error) {
    errorMsg.value = error instanceof Error ? error.message : 'Ağ arayüzleri listelenemedi'
  } finally {
    isLoadingInterfaces.value = false
  }
}

async function resolveMac() {
  if (!form.destinationIp || !form.interfaceName) {
    return
  }

  isResolvingMac.value = true

  try {
    const response = await resolveDestinationMac({
      interfaceName: form.interfaceName,
      destinationIp: form.destinationIp,
    })
    resolvedMac.value = response.macAddress
  } catch {
    resolvedMac.value = null
  } finally {
    isResolvingMac.value = false
  }
}

async function sendPacket() {
  if (!form.destinationPort) {
    errorMsg.value = 'Hedef port zorunludur'
    return
  }

  isSending.value = true
  errorMsg.value = ''
  result.value = null

  try {
    result.value = await buildAndSendPacket({
      interface: form.interfaceName,
      protocol: form.protocol,
      destinationIp: form.destinationIp,
      destinationPort: form.destinationPort,
      payload: form.payload,
      flags: form.protocol === 'tcp' ? form.flags : undefined,
      sourcePort: form.sourcePort || undefined,
      destinationMac: form.destinationMac || undefined,
    })
  } catch (error) {
    errorMsg.value = error instanceof Error ? error.message : 'Paket gönderilemedi'
  } finally {
    isSending.value = false
  }
}

loadInterfaces()
</script>

<template>
  <ToolCard eyebrow="Ağ" title="Paket Oluşturucu" :icon="Hammer">
    <PacketBuilderForm
      v-model:form="form"
      :interfaces="interfaces"
      :is-loading-interfaces="isLoadingInterfaces"
      :is-resolving-mac="isResolvingMac"
      :is-sending="isSending"
      :resolved-mac="resolvedMac"
      @refresh-interfaces="loadInterfaces"
      @resolve-mac="resolveMac"
      @submit="sendPacket"
    />
    <PacketBuilderResult :error="errorMsg" :result="result" />
  </ToolCard>
</template>

<script setup lang="ts">
import { Plug } from '@lucide/vue'
import { reactive, ref, watch } from 'vue'
import PortCheckForm from '../components/port/PortCheckForm.vue'
import PortResult from '../components/port/PortResult.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { PortCheckRequest, PortCheckResponse } from '../model/network'
import { checkPort } from '../services/port-checker'

const props = defineProps<{
  initialTarget: string
}>()

let portState = reactive<PortCheckRequest>({
  target: 'example.com',
  port: 443,
  timeoutMs: 3000,
})

const portResult = ref<PortCheckResponse | null>(null)
const portError = ref('')
const isCheckingPort = ref(false)

watch(
  () => props.initialTarget,
  (target) => {
    if (target) {
      portState.target = target
      portResult.value = null
      portError.value = ''
    }
  },
  { immediate: true },
)

async function runPortCheck() {
  portError.value = ''
  portResult.value = null
  isCheckingPort.value = true

  try {
    portResult.value = await checkPort({
      target: portState.target,
      port: Number(portState.port),
      timeoutMs: Number(portState.timeoutMs),
    })
  } catch (error) {
    portError.value = error instanceof Error ? error.message : 'Port kontrolü başarısız oldu'
  } finally {
    isCheckingPort.value = false
  }
}
</script>

<template>
  <ToolCard eyebrow="Port" title="Port Kontrolü" :icon="Plug">
    <PortCheckForm v-model:form="portState" :is-checking="isCheckingPort" @submit="runPortCheck" />
    <PortResult
      :error="portError"
      :port="portState.port"
      :result="portResult"
      :target="portState.target"
    />
  </ToolCard>
</template>

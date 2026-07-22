<script setup lang="ts">
import { Calculator, TriangleAlert } from '@lucide/vue'
import { computed, reactive, ref } from 'vue'
import SubnetInputForm from '../components/subnet/SubnetInputForm.vue'
import SubnetList from '../components/subnet/SubnetList.vue'
import SubnetResultTable from '../components/subnet/SubnetResultTable.vue'
import SubnetSummaryCard from '../components/subnet/SubnetSummaryCard.vue'
import ToolCard from '../components/ui/ToolCard.vue'
import type { SubnetFormState } from '../model/network'
import { calculateSubnet } from '../services/subnet'

let subnetState = reactive<SubnetFormState>({
  ipAddress: '192.168.0.1',
  cidr: 24,
  moveCidr: '',
})

const copiedKey = ref('')

const effectiveMoveCidr = computed(() => {
  const value = Number(subnetState.moveCidr)
  if (subnetState.moveCidr === '' || Number.isNaN(value)) {
    return Number(subnetState.cidr)
  }

  return value
})

const subnetCalculation = computed(() => {
  try {
    return {
      data: calculateSubnet(subnetState.ipAddress, Number(subnetState.cidr), effectiveMoveCidr.value),
      error: '',
    }
  } catch (error) {
    return {
      data: null,
      error: error instanceof Error ? error.message : 'Subnet hesaplama başarısız oldu',
    }
  }
})

const hasMove = computed(() => {
  const result = subnetCalculation.value.data
  return Boolean(result && result.moveMode !== 'same')
})

async function copyNetwork(value: string) {
  await navigator.clipboard.writeText(value)
  copiedKey.value = 'network'

  window.setTimeout(() => {
    if (copiedKey.value === 'network') {
      copiedKey.value = ''
    }
  }, 1400)
}
</script>

<template>
  <ToolCard eyebrow="Subnet" title="Subnet Hesaplama" :icon="Calculator">
    <SubnetInputForm v-model:form="subnetState" />

    <p
      v-if="subnetCalculation.error"
      class="mx-5 mb-5 flex items-center gap-2 rounded-sm border border-danger/20 bg-danger-bg px-4 py-3 text-sm font-semibold text-danger shadow-[inset_3px_0_0_var(--color-danger)]"
    >
      <TriangleAlert :size="17" />
      {{ subnetCalculation.error }}
    </p>

    <template v-if="subnetCalculation.data">
      <SubnetResultTable :result="subnetCalculation.data" />
      <SubnetSummaryCard
        :copied="copiedKey === 'network'"
        :result="subnetCalculation.data"
        @copy="copyNetwork(`${subnetCalculation.data.network}/${subnetCalculation.data.cidr}`)"
      />
      <SubnetList v-if="hasMove" :result="subnetCalculation.data" />
    </template>
  </ToolCard>
</template>

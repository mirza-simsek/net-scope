<script setup lang="ts">
import { Play, RefreshCw, Square } from '@lucide/vue'
import type { PacketCaptureFormState, PacketCaptureInterface } from '../../model/network'
import FieldLabel from '../ui/FieldLabel.vue'

defineProps<{
  interfaces: PacketCaptureInterface[]
  isCapturing: boolean
  isLoadingInterfaces: boolean
}>()

const form = defineModel<PacketCaptureFormState>('form', { required: true })
const emit = defineEmits<{
  refreshInterfaces: []
  start: []
  stop: []
}>()
</script>

<template>
  <form class="grid gap-4 p-5" @submit.prevent="isCapturing ? emit('stop') : emit('start')">
    <div class="grid gap-4 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(120px,0.3fr)]">
      <FieldLabel label="Ağ Arayüzü">
        <select
          v-model="form.interfaceName"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
          :disabled="isCapturing"
        >
          <option v-if="interfaces.length === 0" value="">Arayüz bulunamadı</option>
          <option v-for="item in interfaces" :key="item.name" :value="item.name">
            {{ item.description || item.name }}{{ item.addresses.length > 0 ? ` — ${item.addresses.join(', ')}` : '' }}
          </option>
        </select>
      </FieldLabel>

      <FieldLabel label="Filtre (BPF)">
        <input
          v-model="form.filter"
          type="text"
          placeholder="Örneğin: tcp port 443"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
          :disabled="isCapturing"
        >
      </FieldLabel>

      <FieldLabel label="Maks. Paket">
        <input
          v-model.number="form.maxPackets"
          type="number"
          min="1"
          max="5000"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
          :disabled="isCapturing"
        >
      </FieldLabel>
    </div>

    <div class="flex flex-wrap gap-3">
      <button
        type="button"
        class="inline-flex min-h-11 items-center gap-2 rounded-sm border border-border bg-surface px-4 text-sm font-semibold text-primary transition enabled:hover:bg-primary-subtle enabled:active:bg-primary-pressed focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:text-ink-muted"
        :disabled="isCapturing || isLoadingInterfaces"
        @click="emit('refreshInterfaces')"
      >
        <RefreshCw :class="{ 'animate-spin': isLoadingInterfaces }" :size="18" />
        Arayüzleri Yenile
      </button>

      <button
        v-if="!isCapturing"
        class="inline-flex min-h-11 items-center gap-2 rounded-sm bg-primary px-4 text-sm font-semibold text-white transition enabled:hover:bg-primary-hover enabled:active:bg-primary-active focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:bg-subtle disabled:text-ink-muted"
        type="submit"
        :disabled="!form.interfaceName"
      >
        <Play :size="18" />
        Yakalamayı Başlat
      </button>
      <button
        v-else
        class="inline-flex min-h-11 items-center gap-2 rounded-sm bg-danger px-4 text-sm font-semibold text-white transition hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2"
        type="submit"
      >
        <Square :size="18" />
        Durdur
      </button>
    </div>
  </form>
</template>

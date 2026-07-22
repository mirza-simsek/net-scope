<script setup lang="ts">
import { RefreshCw, Send } from '@lucide/vue'
import type { PacketBuilderFormState, PacketBuilderInterface } from '../../model/network'
import FieldLabel from '../ui/FieldLabel.vue'

defineProps<{
  interfaces: PacketBuilderInterface[]
  isLoadingInterfaces: boolean
  isResolvingMac: boolean
  isSending: boolean
  resolvedMac: string | null
}>()

const form = defineModel<PacketBuilderFormState>('form', { required: true })
const emit = defineEmits<{
  refreshInterfaces: []
  resolveMac: []
  submit: []
}>()

const tcpFlagKeys = ['syn', 'ack', 'fin', 'rst', 'psh'] as const
</script>

<template>
  <form class="grid gap-4 p-5" @submit.prevent="emit('submit')">
    <div class="grid gap-4 md:grid-cols-2">
      <FieldLabel label="Ağ Arayüzü">
        <div class="flex gap-2">
          <select
            v-model="form.interfaceName"
            class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
          >
            <option v-if="interfaces.length === 0" value="">Arayüz bulunamadı</option>
            <option v-for="item in interfaces" :key="item.name" :value="item.name">
              {{ item.name }} — {{ item.ip || 'IP yok' }}
            </option>
          </select>
          <button
            type="button"
            class="inline-flex min-h-11 shrink-0 items-center justify-center rounded-sm border border-border bg-surface px-3 text-primary transition hover:bg-primary-subtle"
            title="Arayüzleri yenile"
            @click="emit('refreshInterfaces')"
          >
            <RefreshCw :class="{ 'animate-spin': isLoadingInterfaces }" :size="18" />
          </button>
        </div>
      </FieldLabel>

      <FieldLabel label="Protokol">
        <div class="flex gap-2">
          <button
            type="button"
            class="min-h-11 flex-1 rounded-sm border px-4 text-sm font-semibold transition"
            :class="form.protocol === 'udp'
              ? 'border-transparent bg-primary text-white'
              : 'border-border bg-surface text-ink-secondary hover:bg-primary-subtle'"
            @click="form.protocol = 'udp'"
          >
            UDP
          </button>
          <button
            type="button"
            class="min-h-11 flex-1 rounded-sm border px-4 text-sm font-semibold transition"
            :class="form.protocol === 'tcp'
              ? 'border-transparent bg-primary text-white'
              : 'border-border bg-surface text-ink-secondary hover:bg-primary-subtle'"
            @click="form.protocol = 'tcp'"
          >
            TCP
          </button>
        </div>
      </FieldLabel>
    </div>

    <div class="grid gap-4 md:grid-cols-2">
      <FieldLabel label="Hedef IP">
        <input
          v-model="form.destinationIp"
          type="text"
          autocomplete="off"
          placeholder="192.168.1.20"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
          @blur="emit('resolveMac')"
        >
      </FieldLabel>

      <FieldLabel label="Hedef Port">
        <input
          v-model.number="form.destinationPort"
          type="number"
          min="1"
          max="65535"
          placeholder="53"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
      </FieldLabel>
    </div>

    <FieldLabel label="Mesaj / Payload">
      <textarea
        v-model="form.payload"
        rows="4"
        placeholder="Gönderilecek veri..."
        class="w-full rounded-sm border border-border bg-surface px-3 py-2 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
      />
    </FieldLabel>

    <FieldLabel v-if="form.protocol === 'tcp'" label="TCP Bayrakları">
      <div class="flex flex-wrap gap-4">
        <label v-for="flag in tcpFlagKeys" :key="flag" class="inline-flex items-center gap-2 text-sm font-medium text-ink-secondary">
          <input v-model="form.flags[flag]" type="checkbox" class="size-4 rounded-sm border-border text-primary focus:ring-primary-ring">
          {{ flag.toUpperCase() }}
        </label>
      </div>
    </FieldLabel>

    <details class="rounded-sm border border-border">
      <summary class="cursor-pointer px-4 py-3 text-sm font-semibold text-ink-secondary">Gelişmiş Ayarlar</summary>
      <div class="grid gap-4 border-t border-border p-4 md:grid-cols-2">
        <FieldLabel label="Kaynak Port (boş = otomatik)">
          <input
            v-model.number="form.sourcePort"
            type="number"
            min="1"
            max="65535"
            class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 text-sm text-ink outline-none transition hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
          >
        </FieldLabel>

        <FieldLabel label="Hedef MAC (boş = otomatik)">
          <input
            v-model="form.destinationMac"
            type="text"
            :placeholder="isResolvingMac ? 'çözülüyor...' : (resolvedMac || 'otomatik bulunacak')"
            class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
          >
        </FieldLabel>
      </div>
    </details>

    <button
      class="inline-flex min-h-11 items-center justify-center gap-2 rounded-sm bg-primary px-4 text-sm font-semibold text-white transition enabled:hover:bg-primary-hover enabled:active:bg-primary-active focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:bg-subtle disabled:text-ink-muted"
      type="submit"
      :disabled="isSending || !form.interfaceName"
    >
      <RefreshCw v-if="isSending" class="animate-spin" :size="18" />
      <Send v-else :size="18" />
      {{ isSending ? 'Gönderiliyor...' : 'Paketi Gönder' }}
    </button>
  </form>
</template>

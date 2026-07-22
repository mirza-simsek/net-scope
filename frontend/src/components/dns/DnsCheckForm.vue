<script setup lang="ts">
import { RefreshCw, Search } from '@lucide/vue'
import type { DnsCheckRequest, DnsRecordType } from '../../model/network'
import FieldLabel from '../ui/FieldLabel.vue'

const RECORD_TYPES: DnsRecordType[] = ['A', 'AAAA', 'CNAME', 'MX', 'NS', 'TXT']

defineProps<{
  isChecking: boolean
}>()

const form = defineModel<DnsCheckRequest>('form', { required: true })
const emit = defineEmits<{
  submit: []
}>()
</script>

<template>
  <form class="grid gap-4 p-5" @submit.prevent="emit('submit')">
    <div class="grid gap-4 md:grid-cols-[minmax(0,1fr)_minmax(120px,0.35fr)]">
      <FieldLabel label="Domain">
        <input
          v-model="form.domain"
          type="text"
          autocomplete="off"
          placeholder="example.com"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
      </FieldLabel>

      <FieldLabel label="Kayıt Tipi">
        <select
          v-model="form.recordType"
          class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
        >
          <option v-for="recordType in RECORD_TYPES" :key="recordType" :value="recordType">
            {{ recordType }}
          </option>
        </select>
      </FieldLabel>
    </div>

    <div class="flex flex-wrap items-center gap-3">
      <button
        class="inline-flex min-h-11 items-center gap-2 rounded-sm bg-primary px-4 text-sm font-semibold text-white transition enabled:hover:bg-primary-hover enabled:active:bg-primary-active focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:bg-subtle disabled:text-ink-muted"
        type="submit"
        :disabled="isChecking"
      >
        <RefreshCw v-if="isChecking" class="animate-spin" :size="18" />
        <Search v-else :size="18" />
        {{ isChecking ? 'Sorgulanıyor' : 'DNS Kayıtlarını Sorgula' }}
      </button>
    </div>
  </form>
</template>

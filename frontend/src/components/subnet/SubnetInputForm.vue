<script setup lang="ts">
import type { SubnetFormState } from '../../model/network'
import FieldLabel from '../ui/FieldLabel.vue'

const form = defineModel<SubnetFormState>('form', { required: true })
</script>

<template>
  <div class="grid gap-4 p-5 md:grid-cols-[minmax(0,1fr)_minmax(110px,0.25fr)_minmax(140px,0.3fr)]">
    <FieldLabel label="Adres">
      <input
        v-model="form.ipAddress"
        type="text"
        inputmode="decimal"
        placeholder="192.168.0.1"
        class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
      >
    </FieldLabel>

    <FieldLabel label="CIDR">
      <input
        v-model.number="form.cidr"
        type="number"
        min="0"
        max="32"
        class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
      >
    </FieldLabel>

    <FieldLabel label="Taşı">
      <input
        v-model="form.moveCidr"
        type="number"
        min="0"
        max="32"
        placeholder="26"
        class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
      >
    </FieldLabel>
  </div>
</template>

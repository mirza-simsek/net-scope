<script setup lang="ts">
import { RefreshCw, Search } from '@lucide/vue'
import type { WhoisRequest } from '../../model/network'
import FieldLabel from '../ui/FieldLabel.vue'

defineProps<{
  isLookingUp: boolean
}>()

const form = defineModel<WhoisRequest>('form', { required: true })
const emit = defineEmits<{
  submit: []
}>()
</script>

<template>
  <form class="grid gap-4 p-5" @submit.prevent="emit('submit')">
    <FieldLabel label="Domain">
      <input
        v-model="form.domain"
        type="text"
        autocomplete="off"
        placeholder="example.com"
        class="min-h-11 w-full rounded-sm border border-border bg-surface px-3 font-mono text-sm text-ink outline-none transition placeholder:text-ink-muted hover:border-border-strong focus:border-primary focus:ring-[3px] focus:ring-primary-ring"
      >
    </FieldLabel>

    <div class="flex flex-wrap items-center gap-3">
      <button
        class="inline-flex min-h-11 items-center gap-2 rounded-sm bg-primary px-4 text-sm font-semibold text-white transition enabled:hover:bg-primary-hover enabled:active:bg-primary-active focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2 disabled:bg-subtle disabled:text-ink-muted"
        type="submit"
        :disabled="isLookingUp"
      >
        <RefreshCw v-if="isLookingUp" class="animate-spin" :size="18" />
        <Search v-else :size="18" />
        {{ isLookingUp ? 'Sorgulanıyor' : 'Whois Sorgula' }}
      </button>
    </div>
  </form>
</template>

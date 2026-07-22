<script setup lang="ts">
import { ChevronRight } from '@lucide/vue'

defineProps<{
  title: string
}>()

const emit = defineEmits<{
  navigateHome: []
}>()
</script>

<template>
  <nav class="flex items-center gap-1.5 text-sm" aria-label="breadcrumb">
    <button
      type="button"
      class="text-ink-secondary transition hover:text-ink"
      @click="emit('navigateHome')"
    >
      Ana Sayfa
    </button>
    <template v-if="title !== 'Ana Sayfa'">
      <ChevronRight :size="14" class="text-ink-muted" />
      <span class="font-medium text-ink">{{ title }}</span>
    </template>
  </nav>
</template>

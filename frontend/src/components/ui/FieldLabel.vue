<script setup lang="ts">
defineProps<{
  label: string
}>()
</script>

<template>
  <label class="grid min-w-0 gap-2">
    <span class="text-xs font-semibold uppercase tracking-label text-ink-secondary">{{ label }}</span>
    <slot />
  </label>
</template>

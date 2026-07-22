<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{
  eyebrow: string
  icon: Component
  title: string
}>()
</script>

<template>
  <section class="overflow-hidden rounded-md border border-border bg-surface shadow-card">
    <div class="flex min-h-18 items-center gap-3 border-b border-border px-5 py-4">
      <div class="grid size-10 shrink-0 place-items-center rounded-md bg-primary-subtle text-primary">
        <component :is="icon" :size="20" />
      </div>

      <div class="min-w-0">
        <span class="text-xs font-semibold uppercase tracking-label text-ink-secondary">{{ eyebrow }}</span>
        <h2 class="mt-0.5 truncate text-base font-semibold text-ink">{{ title }}</h2>
      </div>

      <div class="ml-auto">
        <slot name="actions" />
      </div>
    </div>

    <slot />
  </section>
</template>

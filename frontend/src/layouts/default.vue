<script setup lang="ts">
import { provide, ref } from 'vue'
import AppSidebar from './components/AppSidebar.vue'
import AppTopbar from './components/AppTopbar.vue'
import type { ToolKey } from '../model/tool'

defineProps<{
  title: string
}>()

const activeTool = defineModel<ToolKey>('activeTool', { required: true })

const sidebarCollapsed = ref(false)

provide('sidebarCollapsed', sidebarCollapsed)
</script>

<template>
  <div class="min-h-screen text-ink">
    <div
      class="min-h-screen lg:grid"
      :class="sidebarCollapsed ? 'lg:grid-cols-[64px_minmax(0,1fr)]' : 'lg:grid-cols-[260px_minmax(0,1fr)]'"
      :style="{ transition: 'grid-template-columns 200ms ease' }"
    >
      <AppSidebar v-model:active-tool="activeTool" />

      <div class="flex min-h-screen min-w-0 flex-col">
        <main class="mx-auto grid w-full min-w-0 max-w-7xl flex-1 content-start gap-4 px-4 py-5 sm:px-6 lg:px-8 lg:py-8">
          <AppTopbar :title="title" @navigate-home="activeTool = 'home'" />
          <slot />
        </main>
      </div>
    </div>
  </div>
</template>

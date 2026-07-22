<script setup lang="ts">
import { computed, reactive } from 'vue'
import type { DnsServerResult } from '../../model/network'
import { WORLD_MAP_HEIGHT, WORLD_MAP_PATH, WORLD_MAP_WIDTH } from './world-map'

// world-map.ts'deki projeksiyonla ayni sinirlar (85K-60G arasi kirpilmis)
const LAT_TOP = 85
const LAT_BOTTOM = -60

const props = defineProps<{
  servers: DnsServerResult[]
}>()

const markers = computed(() =>
  props.servers.map((server) => ({
    server,
    x: ((server.lng + 180) / 360) * WORLD_MAP_WIDTH,
    y: ((LAT_TOP - server.lat) / (LAT_TOP - LAT_BOTTOM)) * WORLD_MAP_HEIGHT,
  })),
)

function markerClass(status: DnsServerResult['status']) {
  const classes: Record<DnsServerResult['status'], string> = {
    success: 'fill-success',
    not_found: 'fill-warning',
    error: 'fill-danger',
  }

  return classes[status]
}

const tooltip = reactive<{
  visible: boolean
  top: number
  left: number
  server: DnsServerResult | null
}>({ visible: false, top: 0, left: 0, server: null })

function showTooltip(e: MouseEvent, server: DnsServerResult) {
  const rect = (e.currentTarget as SVGCircleElement).getBoundingClientRect()
  tooltip.server = server
  tooltip.top = rect.top - 8
  tooltip.left = rect.left + rect.width / 2
  tooltip.visible = true
}

function hideTooltip() {
  tooltip.visible = false
}
</script>

<template>
  <div class="rounded-md border border-border bg-surface p-3">
    <svg
      :viewBox="`0 0 ${WORLD_MAP_WIDTH} ${WORLD_MAP_HEIGHT}`"
      class="w-full"
      role="img"
      aria-label="DNS sunucularının dünya haritası üzerindeki konumları"
    >
      <path :d="WORLD_MAP_PATH" class="fill-border stroke-border-strong" stroke-width="0.3" />

      <circle
        v-for="marker in markers"
        :key="marker.server.ip"
        :cx="marker.x"
        :cy="marker.y"
        r="7"
        class="map-marker cursor-pointer stroke-surface"
        :class="markerClass(marker.server.status)"
        stroke-width="2"
        @mouseenter="showTooltip($event, marker.server)"
        @mouseleave="hideTooltip"
      />
    </svg>

    <p class="mt-2 text-xs text-ink-muted">
      Konumlar sağlayıcı merkezini gösterir; anycast nedeniyle sorgunun fiziksel hedefi farklı olabilir.
    </p>
  </div>

  <Teleport to="body">
    <div
      v-if="tooltip.visible && tooltip.server"
      class="map-tooltip"
      :style="{ top: tooltip.top + 'px', left: tooltip.left + 'px' }"
    >
      <strong class="block">{{ tooltip.server.server }}</strong>
      <span class="block opacity-75">{{ tooltip.server.location }} · {{ tooltip.server.ip }}</span>
      <span v-if="tooltip.server.status === 'success'" class="mt-1 block font-mono">
        {{ tooltip.server.values.join(', ') }}
      </span>
      <span v-else class="mt-1 block">{{ tooltip.server.message }}</span>
    </div>
  </Teleport>
</template>

<style scoped>
.map-marker {
  transition: r 150ms ease;
}

.map-marker:hover {
  r: 9;
}

.map-tooltip {
  position: fixed;
  z-index: 50;
  transform: translate(-50%, -100%);
  max-width: 280px;
  border-radius: 0.375rem;
  background-color: var(--color-ink);
  padding: 0.375rem 0.625rem;
  font-size: 0.75rem;
  color: #fff;
  pointer-events: none;
  box-shadow: 0 4px 12px rgba(15, 23, 42, 0.25);
}
</style>

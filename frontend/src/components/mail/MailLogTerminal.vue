<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import type { MailDirection, MailLogEvent } from '../../model/mail'

const props = defineProps<{
  logs: MailLogEvent[]
}>()

const scrollContainer = ref<HTMLDivElement | null>(null)
const autoScroll = ref(true)

function handleScroll() {
  const el = scrollContainer.value
  if (!el) {
    return
  }
  autoScroll.value = el.scrollHeight - el.scrollTop - el.clientHeight < 60
}

watch(
  () => props.logs.length,
  async () => {
    if (!autoScroll.value) {
      return
    }
    await nextTick()
    const el = scrollContainer.value
    if (el) {
      el.scrollTop = el.scrollHeight
    }
  },
)

// Yön → renkli işaret ve etiket. C→S bizden çıkan, S→C sunucudan gelen satır.
const directionMeta: Record<MailDirection, { symbol: string; class: string }> = {
  'C→S': { symbol: '→', class: 'text-sky-400' },
  'S→C': { symbol: '←', class: 'text-emerald-400' },
  bilgi: { symbol: 'ℹ', class: 'text-amber-400' },
  hata: { symbol: '✕', class: 'text-rose-400' },
}

const layerClass: Record<string, string> = {
  DNS: 'bg-violet-500/15 text-violet-300',
  TCP: 'bg-sky-500/15 text-sky-300',
  TLS: 'bg-emerald-500/15 text-emerald-300',
  AUTH: 'bg-amber-500/15 text-amber-300',
  SMTP: 'bg-blue-500/15 text-blue-300',
  PCAP: 'bg-fuchsia-500/15 text-fuchsia-300',
  BİLGİ: 'bg-slate-500/20 text-slate-300',
}

function layerBadge(layer: string) {
  return layerClass[layer] ?? 'bg-slate-500/20 text-slate-300'
}
</script>

<template>
  <div class="grid gap-2 p-5">
    <div class="flex items-center justify-between">
      <span class="text-xs font-semibold uppercase tracking-label text-ink-secondary">Canlı Protokol Günlüğü</span>
      <span class="font-mono text-xs text-ink-muted">{{ logs.length }} satır</span>
    </div>

    <div
      ref="scrollContainer"
      class="max-h-[560px] overflow-auto rounded-md border border-slate-800 bg-slate-950 p-4 font-mono text-xs leading-relaxed"
      @scroll="handleScroll"
    >
      <p v-if="logs.length === 0" class="py-8 text-center text-slate-500">
        Gönderim başlatıldığında DNS'ten kapanışa kadar her adım burada akacak.
      </p>

      <div
        v-for="(event, index) in logs"
        :key="index"
        class="border-b border-slate-900/70 py-1.5 last:border-b-0"
      >
        <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
          <span class="text-slate-600">{{ event.timestamp }}</span>
          <span class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-bold uppercase tracking-wider" :class="layerBadge(event.layer)">
            {{ event.layer }}
          </span>
          <span class="font-bold" :class="directionMeta[event.direction].class">
            {{ directionMeta[event.direction].symbol }}
          </span>
          <span v-if="event.line" class="whitespace-pre-wrap break-all text-slate-100">{{ event.line }}</span>
        </div>
        <p v-if="event.description" class="mt-0.5 pl-1 text-[11px] italic leading-snug text-slate-400">
          {{ event.description }}
        </p>
      </div>
    </div>
  </div>
</template>

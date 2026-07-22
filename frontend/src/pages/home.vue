<script setup lang="ts">
import { Activity, FileText, LayoutGrid, Search, Server, Zap } from '@lucide/vue'
import type { Component } from 'vue'

interface Highlight {
  description: string
  icon: Component
  title: string
}

interface WorkflowStep {
  title: string
  description: string
  icon: Component
}

const workflows: WorkflowStep[] = [
  { 
    title: 'Ağı Keşfedin', 
    description: 'Yerel ağınızdaki cihazları saniyeler içinde tarayın ve aktif IP adreslerini tespit edin.', 
    icon: Search 
  },
  { 
    title: 'Servisleri Analiz Edin', 
    description: 'Hedef cihazlardaki açık portları, çalışan servisleri ve güvenlik durumunu detaylıca inceleyin.', 
    icon: Server 
  },
  { 
    title: 'Sonuçları Raporlayın', 
    description: 'Tüm metrikleri tek bir ekranda toplayın, bağlantı ve erişilebilirlik durumlarını anlık izleyin.', 
    icon: FileText 
  }
]

const highlights: Highlight[] = [
  { title: 'Hızlı tarama', description: 'Ağ keşfi ve port kontrolleri saniyeler içinde sonuçlanır.', icon: Zap },
  { title: 'Tek panel', description: 'Tüm ağ araçları tek arayüzde, sekmeler arasında kaybolmadan.', icon: LayoutGrid },
  { title: 'Veri odaklı', description: 'Teknik değerler ve net metriklerle okunabilir sonuçlar.', icon: Activity },
]
</script>

<template>
  <div class="grid gap-8 pb-8">
    <!-- Hero Section -->
    <section class="pb-8 pt-12 text-center lg:pb-12 lg:pt-16">
      <h1 class="text-hero tracking-tight text-ink">NetScanner</h1>
      <p class="mx-auto mt-4 max-w-2xl text-lg leading-relaxed text-ink-secondary">
        Ağ keşfi, port analizi ve SSL sertifika kontrolünü tek panelde toplayan kurumsal ağ araç seti.
        Cihazları tarayın, servisleri inceleyin, sonuçları net metriklerle okuyun.
      </p>
    </section>

    <!-- Workflow / Introduction Section -->
    <section class="mx-auto w-full max-w-5xl">
      <div class="mb-12 text-center">
        <span class="text-xs font-semibold uppercase tracking-wider text-primary">Nasıl Çalışır?</span>
        <h2 class="mt-2 text-2xl font-bold text-ink sm:text-3xl">Ağınızı uçtan uca kontrol edin</h2>
      </div>

      <div class="relative grid gap-10 md:grid-cols-3 md:gap-8">
        <!-- Connecting line for desktop -->
        <div class="absolute left-[15%] right-[15%] top-8 hidden h-[2px] bg-border md:block"></div>

        <div v-for="step in workflows" :key="step.title" class="relative z-10 flex flex-col items-center text-center">
          <div class="mb-6 grid size-16 place-items-center rounded-full border-4 border-app bg-surface text-primary shadow-sm">
            <component :is="step.icon" :size="24" stroke-width="1.5" />
          </div>
          <h3 class="text-lg font-semibold text-ink">{{ step.title }}</h3>
          <p class="mt-2 max-w-xs text-sm leading-relaxed text-ink-secondary">{{ step.description }}</p>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="mx-auto mt-12 w-full max-w-5xl rounded-lg border border-border bg-surface p-8 shadow-sm sm:p-10">
      <span class="text-xs font-semibold uppercase tracking-wider text-ink-secondary">Neden NetScanner?</span>

      <div class="mt-8 grid gap-8 sm:grid-cols-3">
        <div v-for="item in highlights" :key="item.title" class="flex flex-col gap-4">
          <div class="grid size-10 place-items-center rounded-md bg-subtle text-ink-secondary">
            <component :is="item.icon" :size="20" stroke-width="1.5" />
          </div>
          <div>
            <p class="text-base font-semibold text-ink">{{ item.title }}</p>
            <p class="mt-2 text-sm leading-relaxed text-ink-secondary">{{ item.description }}</p>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

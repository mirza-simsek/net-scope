<script setup lang="ts">
import { Calculator, ChevronsLeft, ChevronsRight, FileSearch, Globe, Hammer, Home, Mail, Network, Plug, Radar, RadioTower, ScanSearch, Search, ShieldCheck } from '@lucide/vue'
import { inject, reactive, type Component, type Ref } from 'vue'
import type { ToolKey } from '../../model/tool'

interface NavItem {
  icon: Component
  key: ToolKey
  label: string
}

const scanItems: NavItem[] = [
  { key: 'network-scan', label: 'Tara', icon: Search },
  { key: 'network-open-ports', label: 'Açık Portlar', icon: RadioTower },
]

const singleItems: NavItem[] = [
  { key: 'port', label: 'Port Kontrolü', icon: Plug },
  { key: 'subnet', label: 'Subnet Hesaplama', icon: Calculator },
  { key: 'ssl-checker', label: 'SSL Sertifika Kontrolü', icon: ShieldCheck },
  { key: 'dns-checker', label: 'DNS Yayılım Kontrolü', icon: Network },
  { key: 'whois', label: 'Whois Sorgulama', icon: FileSearch },
  { key: 'packet-capture', label: 'Paket Yakalama', icon: Radar },
  { key: 'packet-builder', label: 'Paket Oluşturucu', icon: Hammer },
  { key: 'mail-sender', label: 'Mail Gönderici', icon: Mail },
]

const activeTool = defineModel<ToolKey>('activeTool', { required: true })

const collapsed = inject<Ref<boolean>>('sidebarCollapsed')!

function toggleCollapse() {
  collapsed.value = !collapsed.value
}

function itemClass(tool: ToolKey) {
  return [
    'flex min-h-10 w-full items-center gap-3 rounded-sm px-3 py-2.5 text-left text-sm transition',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-offset-2',
    collapsed.value ? 'justify-center' : '',
    activeTool.value === tool
      ? 'bg-nav-active-bg font-semibold text-nav-active-text shadow-[inset_3px_0_0_var(--color-nav-active-bar)]'
      : 'font-medium text-ink-secondary hover:bg-nav-hover-bg hover:text-nav-hover-text active:bg-nav-pressed-bg',
  ]
}

function setTool(tool: ToolKey) {
  activeTool.value = tool
}

const tooltip = reactive({ visible: false, label: '', top: 0, left: 0 })

function showTooltip(e: MouseEvent, label: string) {
  if (!collapsed.value) return
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
  tooltip.label = label
  tooltip.top = rect.top + rect.height / 2
  tooltip.left = rect.right + 8
  tooltip.visible = true
}

function hideTooltip() {
  tooltip.visible = false
}
</script>

<template>
  <aside
    class="sidebar-panel relative z-10 border-b border-border lg:border-b-0 lg:border-r-0 lg:shadow-[4px_0_24px_-6px_rgba(15,23,42,0.18)]"
    :style="{ transition: 'width 200ms ease' }"
  >
    <div class="sidebar-scroll lg:sticky lg:top-0 lg:flex lg:h-screen lg:flex-col lg:overflow-y-auto">
    <!-- Logo / Başlık -->
    <button
      type="button"
      class="flex w-full items-center gap-3 px-4 py-5 text-left transition hover:bg-nav-hover-bg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-inset sm:px-6 lg:px-5"
      :class="collapsed ? 'lg:justify-center lg:px-0' : ''"
      title="Ana sayfaya dön"
      @click="setTool('home')"
    >
      <div class="grid size-10 shrink-0 place-items-center rounded-md bg-primary-subtle text-primary">
        <ScanSearch :size="20" />
      </div>

      <div v-if="!collapsed" class="hidden min-w-0 lg:block">
        <p class="truncate text-lg font-bold text-ink">NetScanner</p>
      </div>
      <!-- Mobilde her zaman göster -->
      <div class="min-w-0 lg:hidden">
        <p class="truncate text-lg font-bold text-ink">NetScanner</p>
      </div>
    </button>

    <nav class="grid gap-1 px-3 pb-5 lg:px-4" :class="collapsed ? 'lg:px-2' : ''" aria-label="Araçlar">
      <!-- Ana Sayfa -->
      <button
        type="button"
        :class="itemClass('home')"
        :aria-current="activeTool === 'home' ? 'page' : undefined"
        @mouseenter="showTooltip($event, 'Ana Sayfa')"
        @mouseleave="hideTooltip"
        @click="setTool('home')"
      >
        <Home :size="18" />
        <span v-if="!collapsed" class="hidden lg:inline">Ana Sayfa</span>
        <span class="lg:hidden">Ana Sayfa</span>
      </button>

      <!-- IP Adresim -->
      <button
        type="button"
        :class="itemClass('my-ip')"
        :aria-current="activeTool === 'my-ip' ? 'page' : undefined"
        @mouseenter="showTooltip($event, 'IP Adresim')"
        @mouseleave="hideTooltip"
        @click="setTool('my-ip')"
      >
        <Globe :size="18" />
        <span v-if="!collapsed" class="hidden lg:inline">IP Adresim</span>
        <span class="lg:hidden">IP Adresim</span>
      </button>

      <!-- Ağ Tarama Grubu -->
      <p v-if="!collapsed" class="hidden px-3 pt-2 text-[11px] font-semibold uppercase tracking-label text-ink-muted lg:block">Ağ Tarama</p>
      <p class="px-3 pt-2 text-[11px] font-semibold uppercase tracking-label text-ink-muted lg:hidden">Ağ Tarama</p>

      <!-- Collapsed: divider yerine sadece ikonlar -->
      <div v-if="collapsed" class="hidden lg:grid lg:gap-1">
        <button
          v-for="item in scanItems"
          :key="item.key"
          type="button"
          :class="itemClass(item.key)"
          :aria-current="activeTool === item.key ? 'page' : undefined"
          @mouseenter="showTooltip($event, item.label)"
          @mouseleave="hideTooltip"
          @click="setTool(item.key)"
        >
          <component :is="item.icon" :size="18" />
        </button>
      </div>

      <!-- Expanded: orijinal stil -->
      <div v-if="!collapsed" class="hidden ml-4 gap-1 border-l border-border py-1 pl-3 lg:grid">
        <button
          v-for="item in scanItems"
          :key="item.key"
          type="button"
          :class="itemClass(item.key)"
          :aria-current="activeTool === item.key ? 'page' : undefined"
          @click="setTool(item.key)"
        >
          <component :is="item.icon" :size="18" />
          <span>{{ item.label }}</span>
        </button>
      </div>

      <!-- Mobil: her zaman expanded -->
      <div class="ml-4 grid gap-1 border-l border-border py-1 pl-3 lg:hidden">
        <button
          v-for="item in scanItems"
          :key="item.key"
          type="button"
          :class="itemClass(item.key)"
          :aria-current="activeTool === item.key ? 'page' : undefined"
          @click="setTool(item.key)"
        >
          <component :is="item.icon" :size="18" />
          <span>{{ item.label }}</span>
        </button>
      </div>

      <!-- Tekil araçlar -->
      <button
        v-for="item in singleItems"
        :key="item.key"
        type="button"
        :class="itemClass(item.key)"
        :aria-current="activeTool === item.key ? 'page' : undefined"
        @mouseenter="showTooltip($event, item.label)"
        @mouseleave="hideTooltip"
        @click="setTool(item.key)"
      >
        <component :is="item.icon" :size="18" />
        <span v-if="!collapsed" class="hidden lg:inline">{{ item.label }}</span>
        <span class="lg:hidden">{{ item.label }}</span>
      </button>
    </nav>

    <!-- Daralma / Genişletme Butonu (sadece desktop) -->
    <div class="mt-auto hidden border-t border-border lg:block">
      <button
        type="button"
        class="flex w-full items-center gap-2 px-4 py-3 text-sm font-medium text-ink-muted transition hover:bg-nav-hover-bg hover:text-ink-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-ring focus-visible:ring-inset"
        :class="collapsed ? 'justify-center px-0' : ''"
        :title="collapsed ? 'Menüyü genişlet' : 'Menüyü daralt'"
        @click="toggleCollapse"
      >
        <ChevronsLeft v-if="!collapsed" :size="18" />
        <ChevronsRight v-else :size="18" />
      </button>
    </div>
    </div>
  </aside>

  <Teleport to="body">
    <span
      v-if="tooltip.visible"
      class="nav-tooltip"
      :style="{ top: tooltip.top + 'px', left: tooltip.left + 'px' }"
    >{{ tooltip.label }}</span>
  </Teleport>
</template>

<style scoped>
.sidebar-scroll {
  background-color: rgba(255, 255, 255, 0.55);
  background-image:
    linear-gradient(to right, rgba(15, 23, 42, 0.015) 1px, transparent 1px),
    linear-gradient(to bottom, rgba(15, 23, 42, 0.015) 1px, transparent 1px);
  background-size: 40px 40px;
}

.nav-tooltip {
  position: fixed;
  z-index: 50;
  transform: translateY(-50%);
  white-space: nowrap;
  border-radius: 0.375rem;
  background-color: var(--color-ink);
  padding: 0.25rem 0.625rem;
  font-size: 0.75rem;
  font-weight: 500;
  color: #fff;
  pointer-events: none;
  box-shadow: 0 4px 12px rgba(15, 23, 42, 0.25);
}
</style>

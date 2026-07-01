<script setup lang="ts">
import {
  Calculator,
  CheckCircle2,
  Copy,
  Network,
  RadioTower,
  RefreshCw,
  Search,
  TriangleAlert,
  XCircle,
} from '@lucide/vue'
import { computed, reactive, ref } from 'vue'
import type { PortCheckResponse } from './model/network'
import { checkPort } from './services/port-checker'
import { calculateSubnet, formatNumber } from './services/subnet'

const subnetState = reactive({
  ipAddress: '192.168.0.1',
  cidr: 24,
  moveCidr: '',
})

const portState = reactive({
  target: 'example.com',
  port: 443,
  timeoutMs: 3000,
})

const commonPorts = [
  { label: 'HTTP', port: 80 },
  { label: 'HTTPS', port: 443 },
  { label: 'SSH', port: 22 },
  { label: 'RDP', port: 3389 },
  { label: 'DNS', port: 53 },
  { label: 'SMTP', port: 25 },
  { label: 'MySQL', port: 3306 },
  { label: 'VNC', port: 5900 },
]

const copiedKey = ref('')
const portResult = ref<PortCheckResponse | null>(null)
const portError = ref('')
const isCheckingPort = ref(false)
const activeTool = ref<'subnet' | 'port'>('subnet')

const activeToolName = computed(() => (activeTool.value === 'subnet' ? 'Subnet Calculator' : 'Port Checker'))
const activeToolScope = computed(() => (activeTool.value === 'subnet' ? 'IP planning' : 'Reachability'))

const effectiveMoveCidr = computed(() => {
  const val = Number(subnetState.moveCidr)
  if (subnetState.moveCidr === '' || Number.isNaN(val)) {
    return Number(subnetState.cidr)
  }
  return val
})

const subnetCalculation = computed(() => {
  try {
    return {
      data: calculateSubnet(subnetState.ipAddress, Number(subnetState.cidr), effectiveMoveCidr.value),
      error: '',
    }
  } catch (error) {
    return {
      data: null,
      error: error instanceof Error ? error.message : 'Subnet calculation failed',
    }
  }
})

const hasMove = computed(() => {
  const d = subnetCalculation.value.data
  return d && d.moveMode !== 'same'
})

const statusIcon = computed(() => {
  if (!portResult.value) {
    return Search
  }

  if (portResult.value.status === 'open') {
    return CheckCircle2
  }

  if (portResult.value.status === 'timeout') {
    return TriangleAlert
  }

  return XCircle
})

async function runPortCheck() {
  portError.value = ''
  portResult.value = null
  isCheckingPort.value = true

  try {
    portResult.value = await checkPort({
      target: portState.target,
      port: Number(portState.port),
      timeoutMs: Number(portState.timeoutMs),
    })
  } catch (error) {
    portError.value = error instanceof Error ? error.message : 'Port check failed'
  } finally {
    isCheckingPort.value = false
  }
}

function setCommonPort(port: number) {
  portState.port = port
}

async function copyText(key: string, value: string) {
  await navigator.clipboard.writeText(value)
  copiedKey.value = key
  window.setTimeout(() => {
    if (copiedKey.value === key) {
      copiedKey.value = ''
    }
  }, 1400)
}

function statusClass(status: string | undefined) {
  return `status-${status ?? 'idle'}`
}

function formatDate(value: string) {
  return new Intl.DateTimeFormat('en-US', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).format(new Date(value))
}
</script>

<template>
  <div class="app-frame">
    <aside class="sidebar">
      <div class="sidebar-brand">
        <div class="brand-mark" aria-hidden="true">
          <Network :size="24" />
        </div>
        <div>
          <span class="eyebrow">Network Tools</span>
          <h1>NetScope</h1>
        </div>
      </div>

      <nav class="side-nav" aria-label="Tools">
        <button
          type="button"
          :class="{ active: activeTool === 'subnet' }"
          :aria-current="activeTool === 'subnet' ? 'page' : undefined"
          @click="activeTool = 'subnet'"
        >
          <Calculator :size="16" />
          <span>Subnet Calculator</span>
        </button>
        <button
          type="button"
          :class="{ active: activeTool === 'port' }"
          :aria-current="activeTool === 'port' ? 'page' : undefined"
          @click="activeTool = 'port'"
        >
          <RadioTower :size="16" />
          <span>Port Checker</span>
        </button>
      </nav>

    </aside>

    <div class="page-shell">
      <header class="topbar">
        <div>
          <span class="eyebrow">{{ activeToolScope }}</span>
          <h2>{{ activeToolName }}</h2>
        </div>
      </header>

      <main class="content-area">
        <!-- ════════════════════════════════════════════
             SUBNET CALCULATOR
             ════════════════════════════════════════════ -->
        <section v-if="activeTool === 'subnet'" id="subnet" class="tool-card">
          <div class="tool-header">
            <div class="tool-icon" aria-hidden="true">
              <Calculator :size="20" />
            </div>
            <div>
              <span class="eyebrow">Subnet</span>
              <h3>Subnet Calculator</h3>
            </div>
          </div>

          <!-- Input Form -->
          <div class="form-grid subnet-form">
            <label class="field">
              <span>Address (Host or Network)</span>
              <input v-model="subnetState.ipAddress" type="text" inputmode="decimal" placeholder="192.168.0.1" />
            </label>

            <label class="field">
              <span>Netmask (CIDR)</span>
              <input v-model.number="subnetState.cidr" type="number" min="0" max="32" />
            </label>

            <label class="field">
              <span>Move to (optional)</span>
              <input v-model="subnetState.moveCidr" type="number" min="0" max="32" placeholder="e.g. 26" />
            </label>
          </div>

          <!-- Error -->
          <p v-if="subnetCalculation.error" class="inline-alert">
            <TriangleAlert :size="17" />
            {{ subnetCalculation.error }}
          </p>

          <!-- Results -->
          <template v-if="subnetCalculation.data">
            <!-- Main Result Table (jodies-style) -->
            <div class="subnet-result-section">
              <table class="subnet-detail-table">
                <tbody>
                  <tr>
                    <td class="label-col">Address:</td>
                    <td class="value-col">{{ subnetCalculation.data.ipAddress }}</td>
                    <td class="binary-col">{{ subnetCalculation.data.binary.address }}</td>
                    <td class="extra-col"></td>
                  </tr>
                  <tr>
                    <td class="label-col">Netmask:</td>
                    <td class="value-col">{{ subnetCalculation.data.subnetMask }} = {{ subnetCalculation.data.cidr }}</td>
                    <td class="binary-col highlight-green">{{ subnetCalculation.data.binary.netmask }}</td>
                    <td class="extra-col"></td>
                  </tr>
                  <tr>
                    <td class="label-col">Wildcard:</td>
                    <td class="value-col">{{ subnetCalculation.data.wildcardMask }}</td>
                    <td class="binary-col">{{ subnetCalculation.data.binary.wildcard }}</td>
                    <td class="extra-col"></td>
                  </tr>
                  <tr class="separator-row"><td colspan="4"></td></tr>
                  <tr>
                    <td class="label-col">Network:</td>
                    <td class="value-col accent">{{ subnetCalculation.data.network }}/{{ subnetCalculation.data.cidr }}</td>
                    <td class="binary-col">{{ subnetCalculation.data.binary.network }}</td>
                    <td class="extra-col tag-info">({{ subnetCalculation.data.classLabel }})</td>
                  </tr>
                  <tr>
                    <td class="label-col">Broadcast:</td>
                    <td class="value-col">{{ subnetCalculation.data.broadcast }}</td>
                    <td class="binary-col">{{ subnetCalculation.data.binary.broadcast }}</td>
                    <td class="extra-col"></td>
                  </tr>
                  <tr>
                    <td class="label-col">HostMin:</td>
                    <td class="value-col">{{ subnetCalculation.data.firstUsable }}</td>
                    <td class="binary-col">{{ subnetCalculation.data.binary.firstUsable }}</td>
                    <td class="extra-col"></td>
                  </tr>
                  <tr>
                    <td class="label-col">HostMax:</td>
                    <td class="value-col">{{ subnetCalculation.data.lastUsable }}</td>
                    <td class="binary-col">{{ subnetCalculation.data.binary.lastUsable }}</td>
                    <td class="extra-col"></td>
                  </tr>
                  <tr>
                    <td class="label-col">Hosts/Net:</td>
                    <td class="value-col">{{ formatNumber(subnetCalculation.data.usableHosts) }}</td>
                    <td class="binary-col"></td>
                    <td class="extra-col tag-scope">({{ subnetCalculation.data.scopeLabel }})</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Copy network button -->
            <div class="result-hero">
              <div>
                <span>Network</span>
                <strong>{{ subnetCalculation.data.network }}/{{ subnetCalculation.data.cidr }}</strong>
              </div>
              <div class="result-hero-meta">
                <span class="result-tag">{{ subnetCalculation.data.classLabel }}</span>
                <span class="result-tag">{{ subnetCalculation.data.ipType }}</span>
                <span class="result-tag">{{ formatNumber(subnetCalculation.data.totalAddresses) }} addresses</span>
              </div>
              <button
                class="icon-button"
                type="button"
                title="Copy network"
                @click="copyText('network', `${subnetCalculation.data.network}/${subnetCalculation.data.cidr}`)"
              >
                <CheckCircle2 v-if="copiedKey === 'network'" :size="17" />
                <Copy v-else :size="17" />
              </button>
            </div>

            <!-- Subnets Section (when moveCidr != cidr) -->
            <template v-if="hasMove">
              <div class="subnets-section">
                <div class="subnets-header">
                  <h4>
                    Subnets
                    <span class="subnets-badge" v-if="subnetCalculation.data.moveMode === 'subnet'">
                      /{{ subnetCalculation.data.cidr }} → /{{ subnetCalculation.data.moveCidr }}
                    </span>
                    <span class="subnets-badge" v-else>
                      /{{ subnetCalculation.data.cidr }} → /{{ subnetCalculation.data.moveCidr }} (Supernet)
                    </span>
                  </h4>
                  <span class="subnets-count">{{ subnetCalculation.data.moveTotal }} subnet{{ subnetCalculation.data.moveTotal > 1 ? 's' : '' }}</span>
                </div>

                <div class="subnets-list">
                  <div
                    v-for="(subnet, idx) in subnetCalculation.data.moveSubnets"
                    :key="idx"
                    class="subnet-item"
                  >
                    <div class="subnet-item-header">
                      <span class="subnet-number">#{{ idx + 1 }}</span>
                      <strong>{{ subnet.network }}/{{ subnet.cidr }}</strong>
                    </div>
                    <table class="subnet-item-table">
                      <tr>
                        <td class="label-col">Network:</td>
                        <td class="value-col accent">{{ subnet.network }}/{{ subnet.cidr }}</td>
                      </tr>
                      <tr>
                        <td class="label-col">Broadcast:</td>
                        <td class="value-col">{{ subnet.broadcast }}</td>
                      </tr>
                      <tr>
                        <td class="label-col">HostMin:</td>
                        <td class="value-col">{{ subnet.firstUsable }}</td>
                      </tr>
                      <tr>
                        <td class="label-col">HostMax:</td>
                        <td class="value-col">{{ subnet.lastUsable }}</td>
                      </tr>
                      <tr>
                        <td class="label-col">Hosts/Net:</td>
                        <td class="value-col">{{ formatNumber(subnet.usableHosts) }}</td>
                      </tr>
                    </table>
                  </div>
                </div>

                <!-- Summary -->
                <div class="subnets-summary" v-if="subnetCalculation.data.moveMode === 'subnet'">
                  <div>
                    <span class="label-col">Subnets:</span>
                    <strong>{{ subnetCalculation.data.moveTotal }}</strong>
                  </div>
                  <div>
                    <span class="label-col">Total Hosts:</span>
                    <strong>{{ formatNumber(subnetCalculation.data.moveTotal * subnetCalculation.data.moveSubnets[0]?.usableHosts) }}</strong>
                  </div>
                </div>
              </div>
            </template>

          </template>
        </section>

        <!-- ════════════════════════════════════════════
             PORT CHECKER
             ════════════════════════════════════════════ -->
        <section v-else id="port" class="tool-card">
          <div class="tool-header">
            <div class="tool-icon" aria-hidden="true">
              <RadioTower :size="20" />
            </div>
            <div>
              <span class="eyebrow">Port</span>
              <h3>Port Checker</h3>
            </div>
          </div>

          <form class="form-grid" @submit.prevent="runPortCheck">
            <label class="field wide">
              <span>Target IP / Domain</span>
              <input v-model="portState.target" type="text" autocomplete="off" />
            </label>

            <label class="field">
              <span>Port</span>
              <input v-model.number="portState.port" type="number" min="1" max="65535" />
            </label>

            <label class="field">
              <span>Timeout</span>
              <select v-model.number="portState.timeoutMs">
                <option :value="1000">1 second</option>
                <option :value="3000">3 seconds</option>
                <option :value="5000">5 seconds</option>
              </select>
            </label>

            <button class="primary-button" type="submit" :disabled="isCheckingPort">
              <RefreshCw v-if="isCheckingPort" class="spin" :size="18" />
              <Search v-else :size="18" />
              {{ isCheckingPort ? 'Checking' : 'Check Port' }}
            </button>
          </form>

          <div class="quick-port-list" aria-label="Common ports">
            <button
              v-for="item in commonPorts"
              :key="item.port"
              type="button"
              :class="{ active: portState.port === item.port }"
              @click="setCommonPort(item.port)"
            >
              {{ item.label }}
              <span>{{ item.port }}</span>
            </button>
          </div>

          <div class="port-result" :class="statusClass(portResult?.status)">
            <component :is="statusIcon" :size="22" />
            <div>
              <strong v-if="portResult">{{ portResult.target }}:{{ portResult.port }} - {{ portResult.status }}</strong>
              <strong v-else-if="portError">Check failed</strong>
              <strong v-else>Ready</strong>
              <span v-if="portResult">
                {{ portResult.message }} in {{ portResult.durationMs }} ms at {{ formatDate(portResult.checkedAt) }}
              </span>
              <span v-else-if="portError">{{ portError }}</span>
              <span v-else>{{ portState.target }}:{{ portState.port }}</span>
            </div>
          </div>
        </section>
      </main>

    </div>
  </div>
</template>

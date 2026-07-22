<script setup lang="ts">
import { computed, ref } from 'vue'
import DefaultLayout from './layouts/default.vue'
import type { ToolKey } from './model/tool'
import { TOOL_META } from './model/tool'
import DnsCheckerPage from './pages/dns-checker.vue'
import HomePage from './pages/home.vue'
import MailSenderPage from './pages/mail-sender.vue'
import MyIpPage from './pages/my-ip.vue'
import NetworkOpenPortsPage from './pages/network-open-ports.vue'
import NetworkScanPage from './pages/network-scan.vue'
import PacketBuilderPage from './pages/packet-builder.vue'
import PacketCapturePage from './pages/packet-capture.vue'
import PortCheckerPage from './pages/port-checker.vue'
import SslCheckerPage from './pages/ssl-checker.vue'
import SubnetCalculatorPage from './pages/subnet-calculator.vue'
import WhoisPage from './pages/whois.vue'
import { useNetworkScanStore } from './store/network-scan'

const activeTool = ref<ToolKey>('home')

const { setSelectedIp } = useNetworkScanStore()

const activeMeta = computed(() => TOOL_META[activeTool.value])

function viewOpenPorts(ip: string) {
  setSelectedIp(ip)
  activeTool.value = 'network-open-ports'
}
</script>

<template>
  <DefaultLayout
    v-model:active-tool="activeTool"
    :title="activeMeta.title"
  >
    <HomePage
      v-if="activeTool === 'home'"
      @navigate="activeTool = $event"
    />
    <NetworkScanPage
      v-else-if="activeTool === 'network-scan'"
      @view-open-ports="viewOpenPorts"
    />
    <NetworkOpenPortsPage v-else-if="activeTool === 'network-open-ports'" />
    <PortCheckerPage
      v-else-if="activeTool === 'port'"
      initial-target=""
    />
    <SslCheckerPage v-else-if="activeTool === 'ssl-checker'" />
    <DnsCheckerPage v-else-if="activeTool === 'dns-checker'" />
    <WhoisPage v-else-if="activeTool === 'whois'" />
    <MyIpPage v-else-if="activeTool === 'my-ip'" />
    <PacketCapturePage v-else-if="activeTool === 'packet-capture'" />
    <PacketBuilderPage v-else-if="activeTool === 'packet-builder'" />
    <MailSenderPage v-else-if="activeTool === 'mail-sender'" />
    <SubnetCalculatorPage v-else />
  </DefaultLayout>
</template>

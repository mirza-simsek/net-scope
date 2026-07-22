export type ToolKey = 'home' | 'network-scan' | 'network-open-ports' | 'port' | 'subnet' | 'ssl-checker' | 'dns-checker' | 'whois' | 'my-ip' | 'packet-capture' | 'packet-builder' | 'mail-sender'

export interface ToolMeta {
  key: ToolKey
  title: string
}

export const TOOL_META = {
  home: {
    key: 'home',
    title: 'Ana Sayfa',
  },
  'network-scan': {
    key: 'network-scan',
    title: 'Ağ Tarama',
  },
  'network-open-ports': {
    key: 'network-open-ports',
    title: 'Açık Portlar',
  },
  port: {
    key: 'port',
    title: 'Port Kontrolü',
  },
  subnet: {
    key: 'subnet',
    title: 'Subnet Hesaplama',
  },
  'ssl-checker': {
    key: 'ssl-checker',
    title: 'SSL Sertifika Kontrolü',
  },
  'dns-checker': {
    key: 'dns-checker',
    title: 'DNS Yayılım Kontrolü',
  },
  whois: {
    key: 'whois',
    title: 'Whois Sorgulama',
  },
  'my-ip': {
    key: 'my-ip',
    title: 'IP Adresim',
  },
  'packet-capture': {
    key: 'packet-capture',
    title: 'Paket Yakalama',
  },
  'packet-builder': {
    key: 'packet-builder',
    title: 'Paket Oluşturucu',
  },
  'mail-sender': {
    key: 'mail-sender',
    title: 'Mail Gönderici (SMTP)',
  },
} satisfies Record<ToolKey, ToolMeta>

import type { NetworkOpenPort } from '../model/network'

export interface PortAction {
  kind: 'command' | 'web'
  label: string
  value: string
}

const ALTERNATIVE_WEB_PORTS = [3000, 5000, 5173, 8000, 8080, 8081, 8443]

export function portAction(ip: string, port: NetworkOpenPort): PortAction | null {
  if (port.port === 443) {
    return { kind: 'web', label: 'HTTPS', value: `https://${ip}` }
  }
  if (port.port === 80) {
    return { kind: 'web', label: 'HTTP', value: `http://${ip}` }
  }
  if (ALTERNATIVE_WEB_PORTS.includes(port.port)) {
    const protocol = port.port === 8443 ? 'https' : 'http'
    return { kind: 'web', label: String(port.port), value: `${protocol}://${ip}:${port.port}` }
  }
  if (port.port === 22) {
    return { kind: 'command', label: 'SSH', value: `ssh ${ip}` }
  }
  if (port.port === 3389) {
    return { kind: 'command', label: 'RDP', value: `mstsc /v:${ip}` }
  }

  return null
}

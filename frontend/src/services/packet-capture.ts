import type { PacketCaptureInterfacesResponse } from '../model/network'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'
const WS_URL = API_URL.replace(/^http/, 'ws')

export async function getPacketCaptureInterfaces(): Promise<PacketCaptureInterfacesResponse> {
  const response = await fetch(`${API_URL}/packet-capture/interfaces`)

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Ağ arayüzleri listelenemedi')
  }

  return response.json()
}

export function openPacketCaptureSocket(params: {
  interfaceName: string
  filter: string
  maxPackets: number
}): WebSocket {
  const query = new URLSearchParams({
    interface: params.interfaceName,
    filter: params.filter,
    maxPackets: String(params.maxPackets),
  })

  return new WebSocket(`${WS_URL}/packet-capture/ws?${query.toString()}`)
}

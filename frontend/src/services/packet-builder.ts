import type { BuildPacketRequest, BuildPacketResponse, PacketBuilderInterfacesResponse, ResolveMacResponse } from '../model/network'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'

export async function getPacketBuilderInterfaces(): Promise<PacketBuilderInterfacesResponse> {
  const response = await fetch(`${API_URL}/packet-builder/interfaces`)

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Ağ arayüzleri listelenemedi')
  }

  return response.json()
}

export async function resolveDestinationMac(params: { interfaceName: string, destinationIp: string }): Promise<ResolveMacResponse> {
  const response = await fetch(`${API_URL}/packet-builder/resolve-mac`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      interface: params.interfaceName,
      destinationIp: params.destinationIp,
    }),
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Hedef MAC adresi çözülemedi')
  }

  return response.json()
}

export async function buildAndSendPacket(request: BuildPacketRequest): Promise<BuildPacketResponse> {
  const response = await fetch(`${API_URL}/packet-builder/build`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(request),
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Paket gönderilemedi')
  }

  return response.json()
}

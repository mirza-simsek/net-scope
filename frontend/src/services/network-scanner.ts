import type {
  LocalNetworkResponse,
  NetworkScanRequest,
  NetworkScanResponse,
  WakeOnLANRequest,
  WakeOnLANResponse,
} from '../model/network'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'

export async function scanNetwork(input: NetworkScanRequest): Promise<NetworkScanResponse> {
  const response = await fetch(`${API_URL}/network/scan`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(input),
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Ağ taraması başarısız oldu')
  }

  return response.json()
}

export async function getLocalNetwork(): Promise<LocalNetworkResponse> {
  const response = await fetch(`${API_URL}/network/local`)

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Yerel ağ tespit edilemedi')
  }

  return response.json()
}

export async function wakeOnLAN(input: WakeOnLANRequest): Promise<WakeOnLANResponse> {
  const response = await fetch(`${API_URL}/network/wake`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(input),
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Wake-on-LAN paketi gönderilemedi')
  }

  return response.json()
}

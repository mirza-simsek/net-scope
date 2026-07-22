import type { DnsCheckRequest, DnsCheckResponse } from '../model/network'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'

export async function checkDns(input: DnsCheckRequest): Promise<DnsCheckResponse> {
  const response = await fetch(`${API_URL}/dns/check`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(input),
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'DNS sorgusu başarısız oldu')
  }

  return response.json()
}

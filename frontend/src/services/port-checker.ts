import type { PortCheckRequest, PortCheckResponse } from '../model/network'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'

export async function checkPort(input: PortCheckRequest): Promise<PortCheckResponse> {
  const response = await fetch(`${API_URL}/ports/check`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(input),
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Port kontrolü başarısız oldu')
  }

  return response.json()
}

import type { MyIPResponse } from '../model/network'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'

export async function getMyIP(): Promise<MyIPResponse> {
  const response = await fetch(`${API_URL}/ip/me`)

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'IP adresi tespit edilemedi')
  }

  return response.json()
}

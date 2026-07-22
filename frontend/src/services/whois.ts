import type { WhoisRequest, WhoisResponse } from '../model/network'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'

export async function lookupWhois(input: WhoisRequest): Promise<WhoisResponse> {
  const response = await fetch(`${API_URL}/whois/lookup`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(input),
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Whois sorgusu başarısız oldu')
  }

  return response.json()
}

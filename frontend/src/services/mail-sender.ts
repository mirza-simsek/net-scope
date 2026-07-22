import type { MailSendRequest, MailStreamMessage } from '../model/mail'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'

// sendMail, backend'in SSE akışını native fetch + ReadableStream ile okur.
// Her `data: {json}` satırı parse edilip onMessage'e verilir. Kütüphane
// (EventSource dahi) kullanılmaz; SSE çerçevelemesini elle çözeriz.
export async function sendMail(
  request: MailSendRequest,
  onMessage: (message: MailStreamMessage) => void,
  signal?: AbortSignal,
): Promise<void> {
  const response = await fetch(`${API_URL}/mail/send`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
    },
    body: JSON.stringify(request),
    signal,
  })

  if (!response.ok) {
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? 'Mail gönderimi başlatılamadı')
  }

  if (!response.body) {
    throw new Error('Sunucu akışı okunamadı')
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { done, value } = await reader.read()
    if (done) {
      break
    }

    buffer += decoder.decode(value, { stream: true })

    // SSE olayları boş satırla (\n\n) ayrılır.
    let separatorIndex = buffer.indexOf('\n\n')
    while (separatorIndex !== -1) {
      const rawEvent = buffer.slice(0, separatorIndex)
      buffer = buffer.slice(separatorIndex + 2)
      dispatchEvent(rawEvent, onMessage)
      separatorIndex = buffer.indexOf('\n\n')
    }
  }

  // Akış kapanırken tamponda kalan son olay varsa işle.
  if (buffer.trim().length > 0) {
    dispatchEvent(buffer, onMessage)
  }
}

function dispatchEvent(rawEvent: string, onMessage: (message: MailStreamMessage) => void) {
  // Bir olay birden fazla "data:" satırı içerebilir; hepsini birleştiririz.
  const dataLines = rawEvent
    .split('\n')
    .filter((line) => line.startsWith('data:'))
    .map((line) => line.slice(5).trimStart())

  if (dataLines.length === 0) {
    return
  }

  const payload = dataLines.join('\n')
  try {
    onMessage(JSON.parse(payload) as MailStreamMessage)
  } catch {
    // Parse edilemeyen (ör. yorum/heartbeat) satırları sessizce yok say.
  }
}

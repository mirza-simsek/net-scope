export interface MailSendRequest {
  to: string
  subject: string
  body: string
  /** Dolu ise DNS'ten MX çözümlemesi yapılmaz; mail doğrudan bu sunucuya teslim edilir. */
  mxHost: string
}

// Backend'deki aşama sabitleriyle birebir eşleşir (model/mail_send.go).
export type MailStage =
  | 'dns'
  | 'capture'
  | 'tcp'
  | 'greeting'
  | 'tls'
  | 'auth'
  | 'envelope'
  | 'content'
  | 'close'

export type MailDirection = 'C→S' | 'S→C' | 'bilgi' | 'hata'

export interface MailLogEvent {
  type: 'log'
  timestamp: string
  stage: MailStage
  layer: string
  direction: MailDirection
  line: string
  description: string
}

export interface MailSendDone {
  type: 'done'
  to: string
  messageId: string
  queueLine: string
  mxHost: string
  durationMs: number
  sentAt: string
}

export interface MailSendError {
  type: 'error'
  message: string
}

export type MailStreamMessage = MailLogEvent | MailSendDone | MailSendError

export type IpType =
  | 'Private'
  | 'Public'
  | 'CGNAT'
  | 'Loopback'
  | 'Link-local'
  | 'Multicast'
  | 'Reserved'

export interface SubnetResult {
  ipAddress: string
  cidr: number
  moveCidr: number
  moveMode: 'same' | 'subnet' | 'supernet'
  network: string
  broadcast: string
  subnetMask: string
  wildcardMask: string
  firstUsable: string
  lastUsable: string
  totalAddresses: number
  usableHosts: number
  ipType: IpType
  classLabel: string
  scopeLabel: string
  binary: SubnetBinary
  moveTotal: number
  moveSubnets: MoveSubnet[]
}

export interface SubnetBinary {
  address: string
  netmask: string
  wildcard: string
  network: string
  broadcast: string
  firstUsable: string
  lastUsable: string
}

export interface MoveSubnet {
  network: string
  cidr: number
  broadcast: string
  firstUsable: string
  lastUsable: string
  usableHosts: number
}

export interface SubnetFormState {
  ipAddress: string
  cidr: number
  moveCidr: string
}

export interface PortCheckRequest {
  target: string
  port: number
  timeoutMs: number
}

export interface PortCheckResponse {
  success: boolean
  target: string
  port: number
  status: 'open' | 'closed' | 'timeout'
  message: string
  durationMs: number
  checkedAt: string
}

export interface NetworkScanFormState {
  range: string
  timeoutMs: number
}

export interface NetworkScanRequest {
  range: string
  timeoutMs: number
}

export type NetworkScanStatus = 'active' | 'no_response' | 'error'

export interface NetworkScanDevice {
  checkedAt: string
  hostname: string
  ip: string
  latencyMs: number | null
  macAddress: string
  vendor: string
  message: string
  openPorts: NetworkOpenPort[]
  status: NetworkScanStatus
}

export interface NetworkOpenPort {
  port: number
  service: string
}

export interface NetworkScanResponse {
  success: boolean
  scannedCount: number
  activeCount: number
  durationMs: number
  scannedAt: string
  devices: NetworkScanDevice[]
}

export interface LocalNetworkResponse {
  success: boolean
  interfaceName: string
  ip: string
  cidr: number
  network: string
  broadcast: string
  startIp: string
  endIp: string
  hostCount: number
  limited: boolean
}

export interface WakeOnLANRequest {
  macAddress: string
  broadcastIp: string
  port: number
}

export interface WakeOnLANResponse {
  success: boolean
  macAddress: string
  broadcastIp: string
  port: number
  sentAt: string
}

export type SslStatus = 'valid' | 'expiring_soon' | 'expired' | 'invalid'

export interface SslCheckRequest {
  target: string
  port: number
}

export interface SslChainCertificate {
  label: string
  subject: string
  found: boolean
}

export interface SslCheckResponse {
  success: boolean
  target: string
  port: number
  status: SslStatus
  message: string
  issuer: string
  notBefore: string
  notAfter: string
  daysUntilExpiry: number
  durationMs: number
  checkedAt: string
  serialNumber: string
  signatureAlgorithm: string
  fingerprintSha1: string
  fingerprintMd5: string
  chain: SslChainCertificate[]
}

export type DnsRecordType = 'A' | 'AAAA' | 'CNAME' | 'MX' | 'NS' | 'TXT'

export interface DnsCheckRequest {
  domain: string
  recordType: DnsRecordType
}

export type DnsServerStatus = 'success' | 'not_found' | 'error'

export interface DnsServerResult {
  server: string
  ip: string
  location: string
  lat: number
  lng: number
  status: DnsServerStatus
  values: string[]
  message: string
  durationMs: number
}

export interface DnsCheckResponse {
  success: boolean
  domain: string
  recordType: string
  servers: DnsServerResult[]
  durationMs: number
  checkedAt: string
}

export interface WhoisRequest {
  domain: string
}

export interface WhoisResponse {
  success: boolean
  domain: string
  whoisServer: string
  registrar: string
  createdAt: string
  updatedAt: string
  expiresAt: string
  nameServers: string[]
  status: string[]
  raw: string
  durationMs: number
  checkedAt: string
}

export interface MyIPResponse {
  success: boolean
  ip: string
  hostname: string
}

export interface PacketCaptureInterface {
  name: string
  description: string
  addresses: string[]
}

export interface PacketCaptureInterfacesResponse {
  success: boolean
  interfaces: PacketCaptureInterface[]
}

export interface PacketCaptureFormState {
  interfaceName: string
  filter: string
  maxPackets: number
}

export interface PacketLayer {
  name: string
  details: Record<string, string>
}

export interface CapturedPacket {
  number: number
  timestamp: string
  sourceIp: string
  destinationIp: string
  sourcePort: number
  destinationPort: number
  protocol: string
  length: number
  info: string
  layers: PacketLayer[]
}

export type PacketCaptureMessageType = 'packet' | 'error' | 'done'

export interface PacketCaptureMessage {
  type: PacketCaptureMessageType
  packet?: CapturedPacket
  message?: string
  total?: number
}

export type PacketBuilderProtocol = 'tcp' | 'udp'

export interface PacketBuilderInterface {
  name: string
  ip: string
  mac: string
}

export interface PacketBuilderInterfacesResponse {
  success: boolean
  interfaces: PacketBuilderInterface[]
}

export interface TCPFlags {
  syn: boolean
  ack: boolean
  fin: boolean
  rst: boolean
  psh: boolean
}

export interface PacketBuilderFormState {
  interfaceName: string
  protocol: PacketBuilderProtocol
  destinationIp: string
  destinationPort: number | null
  payload: string
  flags: TCPFlags
  sourcePort: number | null
  destinationMac: string
}

export interface ResolveMacResponse {
  success: boolean
  macAddress: string
  viaGateway: boolean
}

export interface BuildPacketRequest {
  interface: string
  protocol: PacketBuilderProtocol
  destinationIp: string
  destinationPort: number
  payload: string
  flags?: TCPFlags
  sourcePort?: number
  destinationMac?: string
}

export interface BuildPacketResponse {
  success: boolean
  sourceIp: string
  sourcePort: number
  destinationMac: string
  viaGateway: boolean
  length: number
  hexDump: string
  summary: string
  sentAt: string
}

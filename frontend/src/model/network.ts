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

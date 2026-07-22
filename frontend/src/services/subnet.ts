import type { IpType, MoveSubnet, SubnetResult } from '../model/network'

const IPV4_SIZE = 2 ** 32
const MAX_RENDERED_MOVES = 64

export function calculateSubnet(ipAddress: string, cidr: number, moveCidr: number): SubnetResult {
  validateCidr(cidr)
  validateCidr(moveCidr)

  const ipNumber = ipToNumber(ipAddress)
  const mask = cidrToMask(cidr)
  const wildcard = IPV4_SIZE - 1 - mask
  const networkNumber = (ipNumber & mask) >>> 0
  const broadcastNumber = (networkNumber + wildcard) >>> 0
  const totalAddresses = 2 ** (32 - cidr)
  const usableHosts = getUsableHostCount(cidr, totalAddresses)
  const firstUsableNumber = cidr >= 31 ? networkNumber : networkNumber + 1
  const lastUsableNumber = cidr >= 31 ? broadcastNumber : broadcastNumber - 1
  const ipType = getIpType(ipNumber)

  return {
    ipAddress: numberToIp(ipNumber),
    cidr,
    moveCidr,
    moveMode: getMoveMode(cidr, moveCidr),
    network: numberToIp(networkNumber),
    broadcast: numberToIp(broadcastNumber),
    subnetMask: numberToIp(mask),
    wildcardMask: numberToIp(wildcard),
    firstUsable: numberToIp(firstUsableNumber),
    lastUsable: numberToIp(lastUsableNumber),
    totalAddresses,
    usableHosts,
    ipType,
    classLabel: getClassLabel(ipNumber),
    scopeLabel: getScopeLabel(ipType),
    binary: {
      address: numberToBinaryIp(ipNumber),
      netmask: numberToBinaryIp(mask),
      wildcard: numberToBinaryIp(wildcard),
      network: numberToBinaryIp(networkNumber),
      broadcast: numberToBinaryIp(broadcastNumber),
      firstUsable: numberToBinaryIp(firstUsableNumber),
      lastUsable: numberToBinaryIp(lastUsableNumber),
    },
    moveTotal: getMoveTotal(cidr, moveCidr),
    moveSubnets: getMoveSubnets(networkNumber, ipNumber, cidr, moveCidr),
  }
}

export function formatNumber(value: number): string {
  return new Intl.NumberFormat('en-US').format(value)
}

function validateCidr(cidr: number) {
  if (!Number.isInteger(cidr) || cidr < 0 || cidr > 32) {
    throw new Error('CIDR 0 ile 32 arasında olmalıdır')
  }
}

function getUsableHostCount(cidr: number, totalAddresses: number): number {
  if (cidr === 32) {
    return 1
  }
  if (cidr === 31) {
    return 2
  }
  return Math.max(totalAddresses - 2, 0)
}

function getMoveMode(cidr: number, moveCidr: number): SubnetResult['moveMode'] {
  if (moveCidr > cidr) {
    return 'subnet'
  }
  if (moveCidr < cidr) {
    return 'supernet'
  }
  return 'same'
}

function getMoveTotal(cidr: number, moveCidr: number): number {
  if (moveCidr > cidr) {
    return 2 ** (moveCidr - cidr)
  }
  return 1
}

function getMoveSubnets(networkNumber: number, ipNumber: number, cidr: number, moveCidr: number): MoveSubnet[] {
  if (moveCidr < cidr) {
    const supernetMask = cidrToMask(moveCidr)
    return [createSubnet((ipNumber & supernetMask) >>> 0, moveCidr)]
  }

  const splitCount = 2 ** (moveCidr - cidr)
  const subnetSize = 2 ** (32 - moveCidr)
  const renderedCount = Math.min(splitCount, MAX_RENDERED_MOVES)
  const subnets: MoveSubnet[] = []

  for (let index = 0; index < renderedCount; index += 1) {
    subnets.push(createSubnet(networkNumber + index * subnetSize, moveCidr))
  }

  return subnets
}

function createSubnet(networkNumber: number, cidr: number): MoveSubnet {
  const totalAddresses = 2 ** (32 - cidr)
  const broadcastNumber = networkNumber + totalAddresses - 1
  const firstUsableNumber = cidr >= 31 ? networkNumber : networkNumber + 1
  const lastUsableNumber = cidr >= 31 ? broadcastNumber : broadcastNumber - 1

  return {
    network: numberToIp(networkNumber),
    cidr,
    broadcast: numberToIp(broadcastNumber),
    firstUsable: numberToIp(firstUsableNumber),
    lastUsable: numberToIp(lastUsableNumber),
    usableHosts: getUsableHostCount(cidr, totalAddresses),
  }
}

function cidrToMask(cidr: number): number {
  if (cidr === 0) {
    return 0
  }

  return (IPV4_SIZE - 2 ** (32 - cidr)) >>> 0
}

function ipToNumber(ip: string): number {
  const parts = ip.trim().split('.')
  if (parts.length !== 4) {
    throw new Error('Geçersiz IPv4 adresi')
  }

  const octets = parts.map((part) => {
    if (!/^\d+$/.test(part)) {
      throw new Error('Geçersiz IPv4 adresi')
    }

    const value = Number(part)
    if (value < 0 || value > 255) {
      throw new Error('IPv4 oktetleri 0 ile 255 arasında olmalıdır')
    }

    return value
  })

  return (((octets[0] * 256 + octets[1]) * 256 + octets[2]) * 256 + octets[3]) >>> 0
}

function numberToIp(value: number): string {
  const normalized = value >>> 0

  return [
    (normalized >>> 24) & 255,
    (normalized >>> 16) & 255,
    (normalized >>> 8) & 255,
    normalized & 255,
  ].join('.')
}

function numberToBinaryIp(value: number): string {
  const normalized = value >>> 0

  return [
    (normalized >>> 24) & 255,
    (normalized >>> 16) & 255,
    (normalized >>> 8) & 255,
    normalized & 255,
  ]
    .map((octet) => octet.toString(2).padStart(8, '0'))
    .join('.')
}

function getIpType(ipNumber: number): IpType {
  const first = (ipNumber >>> 24) & 255
  const second = (ipNumber >>> 16) & 255

  if (first === 10 || (first === 172 && second >= 16 && second <= 31) || (first === 192 && second === 168)) {
    return 'Private'
  }
  if (first === 100 && second >= 64 && second <= 127) {
    return 'CGNAT'
  }
  if (first === 127) {
    return 'Loopback'
  }
  if (first === 169 && second === 254) {
    return 'Link-local'
  }
  if (first >= 224 && first <= 239) {
    return 'Multicast'
  }
  if (first === 0 || first >= 240) {
    return 'Reserved'
  }

  return 'Public'
}

function getClassLabel(ipNumber: number): string {
  const first = (ipNumber >>> 24) & 255

  if (first <= 127) {
    return 'Class A'
  }
  if (first <= 191) {
    return 'Class B'
  }
  if (first <= 223) {
    return 'Class C'
  }
  if (first <= 239) {
    return 'Class D'
  }

  return 'Class E'
}

function getScopeLabel(ipType: IpType): string {
  if (ipType === 'Private') {
    return 'Private Internet'
  }

  return ipType
}

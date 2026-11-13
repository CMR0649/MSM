export type AuthMode = '' | 'none' | 'password' | 'totp'

export interface AuthState {
  mode: AuthMode
  required: boolean
  authenticated: boolean
  local: boolean
  needsSetup: boolean
  setupAllowed: boolean
}

export interface Meta {
  version: string
  commit: string
  shell: 'desktop' | 'web'
  dev: boolean
  auth: AuthState
  web: {
    enabled: boolean
    listen: string
    port: number
  }
}

export type ServerStatus = 'running' | 'stopped' | 'starting' | 'stopping' | 'error'

export interface Server {
  id: string
  name: string
  status: ServerStatus
  core: string
  coreVersion: string
  version: string
  address: string
  port: number
  playersOnline: number
  playersMax: number
  memoryLimitMB: number
  memoryUsedMB: number
  cpu: number
  tps: number
  uptimeSeconds: number
  directory: string
  motd: string
}

export interface MetricPoint {
  t: number
  cpu: number
  memoryMB: number
  players: number
  tps: number
  netInKB: number
  netOutKB: number
}

export interface ConsoleLine {
  t: number
  level: string
  text: string
}

export interface WsEvent {
  type: 'hello' | 'status' | 'metrics' | 'console' | 'created' | string
  serverId?: string
  data?: unknown
}

export interface ApiErrorBody {
  error?: { code?: string; message?: string }
}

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
  downloadSource: 'official' | 'bmcl'
  proxy: {
    enabled: boolean
    type: 'http' | 'socks5'
    host: string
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
  javaPath?: string
  javaVersion?: string
  error?: string
}

export interface JavaRuntime {
  id: string
  kind: string
  version: string
  major: number
  lts: boolean
  vendor: string
  arch: string
  path: string
  home: string
  source: 'managed' | 'system' | 'manual'
  managed: boolean
  disabled: boolean
}

export interface JavaList {
  root: string
  majors: number[]
  runtimes: JavaRuntime[]
}

export interface JavaRecommendation {
  mcVersion: string
  requiredMajor: number
  runtime?: JavaRuntime
  disabledRuntime?: JavaRuntime
}

export interface JavaProgress {
  jobId: string
  major: number
  phase: 'resolving' | 'downloading' | 'extracting' | 'installing' | 'done' | 'error'
  downloaded: number
  total: number
  error?: string
}

export interface ServerSettings {
  properties: Record<string, string>
  memoryMB: number
}

export interface PlayerInfo {
  name: string
  uuid?: string
  online: boolean
  op: boolean
  banned: boolean
}

export interface BackupInfo {
  name: string
  size: number
  modTime: number
  world: string
}

export interface ModEntry {
  name: string
  file: string
  enabled: boolean
  size: number
  modTime: number
}

export interface FileEntry {
  name: string
  path: string
  dir: boolean
  size: number
  modTime: number
}

export interface WorldInfo {
  name: string
  seed: string
  rules: Record<string, string>
  generated: boolean
  running: boolean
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
  type: 'hello' | 'status' | 'metrics' | 'console' | 'created' | 'java' | string
  serverId?: string
  data?: unknown
}

export interface ApiErrorBody {
  error?: { code?: string; message?: string }
}

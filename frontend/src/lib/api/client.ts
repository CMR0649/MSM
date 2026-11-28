import type {
  ApiErrorBody,
  AuthState,
  BackupInfo,
  ConsoleLine,
  FileEntry,
  JavaList,
  JavaRuntime,
  ModEntry,
  PlayerInfo,
  JavaRecommendation,
  Meta,
  MetricPoint,
  Server,
  ServerSettings,
  WorldInfo,
} from './types'

export class ApiError extends Error {
  status: number
  code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

function cookie(name: string): string {
  const prefix = name + '='
  for (const part of document.cookie.split(';')) {
    const item = part.trim()
    if (item.startsWith(prefix)) return decodeURIComponent(item.slice(prefix.length))
  }
  return ''
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  retry = true,
  signal?: AbortSignal,
): Promise<T> {
  const headers: Record<string, string> = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (method !== 'GET' && method !== 'HEAD') {
    headers['X-MSM-CSRF'] = cookie('msm_csrf')
  }
  const res = await fetch('/api/v1' + path, {
    method,
    headers,
    credentials: 'same-origin',
    signal,
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  let data: unknown = null
  try {
    data = await res.json()
  } catch {
    /* empty body */
  }
  if (!res.ok) {
    const err = (data ?? {}) as ApiErrorBody
    const code = err.error?.code ?? 'http_' + res.status
    const message = err.error?.message ?? res.statusText
    if (res.status === 401) {
      window.dispatchEvent(new CustomEvent('msm:unauthorized'))
    }
    if (res.status === 403 && code === 'csrf' && retry) {
      // The CSRF cookie can disappear after a browser restart; fetch meta once
      // to get a fresh one and retry the request.
      await api.meta().catch(() => null)
      return request<T>(method, path, body, false, signal)
    }
    throw new ApiError(res.status, code, message)
  }
  return data as T
}

async function upload<T>(path: string, form: FormData): Promise<T> {
  const res = await fetch('/api/v1' + path, {
    method: 'POST',
    headers: { 'X-MSM-CSRF': cookie('msm_csrf') },
    credentials: 'same-origin',
    body: form,
  })
  let data: unknown = null
  try {
    data = await res.json()
  } catch {
    /* empty body */
  }
  if (!res.ok) {
    const err = (data ?? {}) as ApiErrorBody
    if (res.status === 401) window.dispatchEvent(new CustomEvent('msm:unauthorized'))
    throw new ApiError(res.status, err.error?.code ?? 'http_' + res.status, err.error?.message ?? res.statusText)
  }
  return data as T
}

export const api = {
  meta: () => request<Meta>('GET', '/meta'),
  authState: () => request<AuthState>('GET', '/auth/state'),

  login: (payload: { password?: string; code?: string }) =>
    request<AuthState>('POST', '/auth/login', payload),
  logout: () => request<{ ok: boolean }>('POST', '/auth/logout', {}),
  setup: (payload: { mode: string; password?: string; code?: string }) =>
    request<AuthState>('POST', '/auth/setup', payload),
  setupTOTP: () => request<{ secret: string; url: string }>('POST', '/auth/setup/totp', {}),
  configure: (payload: {
    mode: string
    currentPassword?: string
    currentCode?: string
    password?: string
    totpCode?: string
  }) => request<AuthState>('POST', '/auth/configure', payload),
  beginTOTP: () => request<{ secret: string; url: string }>('POST', '/auth/totp/begin', {}),
  clearSessions: () => request<AuthState>('DELETE', '/auth/sessions'),
  reinitialize: () => request<AuthState>('POST', '/web/reinitialize', {}),

  servers: () => request<{ servers: Server[] }>('GET', '/servers'),
  server: (id: string) => request<Server>('GET', `/servers/${encodeURIComponent(id)}`),
  metrics: (id: string, range: string) =>
    request<{ range: string; points: MetricPoint[] }>(
      'GET',
      `/servers/${encodeURIComponent(id)}/metrics?range=${encodeURIComponent(range)}`,
    ),
  console: (id: string, limit = 50) =>
    request<{ lines: ConsoleLine[] }>(
      'GET',
      `/servers/${encodeURIComponent(id)}/console?limit=${limit}`,
    ),
  logs: (id: string, limit = 2000) =>
    request<{ path: string; lines: string[] }>(
      'GET',
      `/servers/${encodeURIComponent(id)}/logs?limit=${limit}`,
    ),
  files: (id: string, path = '') =>
    request<{ entries: FileEntry[] }>(
      'GET',
      `/servers/${encodeURIComponent(id)}/files?path=${encodeURIComponent(path)}`,
    ),
  createFile: (id: string, path: string, name: string, dir: boolean) =>
    request<{ ok: boolean }>('POST', `/servers/${encodeURIComponent(id)}/files/create`, { path, name, dir }),
  deleteFile: (id: string, path: string) =>
    request<{ ok: boolean }>(
      'DELETE',
      `/servers/${encodeURIComponent(id)}/files?path=${encodeURIComponent(path)}`,
    ),
  uploadFiles: (id: string, path: string, files: File[]) => {
    const form = new FormData()
    for (const file of files) form.append('files', file)
    return upload<{ uploaded: number }>(
      `/servers/${encodeURIComponent(id)}/files/upload?path=${encodeURIComponent(path)}`,
      form,
    )
  },
  mods: (id: string) =>
    request<{ mods: ModEntry[] }>('GET', `/servers/${encodeURIComponent(id)}/mods`),
  uploadMods: (id: string, files: File[]) => {
    const form = new FormData()
    for (const file of files) form.append('files', file)
    return upload<{ uploaded: number }>(`/servers/${encodeURIComponent(id)}/mods/upload`, form)
  },
  toggleMod: (id: string, file: string) =>
    request<{ ok: boolean }>('POST', `/servers/${encodeURIComponent(id)}/mods/toggle`, { file }),
  deleteMod: (id: string, file: string) =>
    request<{ ok: boolean }>(
      'DELETE',
      `/servers/${encodeURIComponent(id)}/mods?file=${encodeURIComponent(file)}`,
    ),
  importServer: (file: File) => {
    const form = new FormData()
    form.append('file', file)
    return upload<Server>('/servers/import', form)
  },
  players: (id: string) =>
    request<{ players: PlayerInfo[] }>('GET', `/servers/${encodeURIComponent(id)}/players`),
  playerAction: (
    id: string,
    name: string,
    action: 'op' | 'deop' | 'ban' | 'unban' | 'gamemode' | 'kill',
    value = '',
  ) =>
    request<{ ok: boolean }>('POST', `/servers/${encodeURIComponent(id)}/players/action`, {
      name,
      action,
      value,
    }),
  backups: (id: string) =>
    request<{ backups: BackupInfo[] }>('GET', `/servers/${encodeURIComponent(id)}/backups`),
  createBackup: (id: string) =>
    request<BackupInfo>('POST', `/servers/${encodeURIComponent(id)}/backups`, {}),
  restoreBackup: (id: string, name: string) =>
    request<{ ok: boolean }>('POST', `/servers/${encodeURIComponent(id)}/backups/restore`, { name }),
  deleteBackup: (id: string, name: string) =>
    request<{ ok: boolean }>(
      'DELETE',
      `/servers/${encodeURIComponent(id)}/backups?name=${encodeURIComponent(name)}`,
    ),
  deleteServer: (id: string) =>
    request<{ deleted: boolean }>('DELETE', `/servers/${encodeURIComponent(id)}`),
  openFolder: (id: string, path = '') =>
    request<{ ok: boolean }>(
      'POST',
      `/servers/${encodeURIComponent(id)}/open-folder?path=${encodeURIComponent(path)}`,
      {},
    ),
  world: (id: string) =>
    request<WorldInfo>('GET', `/servers/${encodeURIComponent(id)}/world`),
  updateWorldRules: (id: string, rules: Record<string, boolean>) =>
    request<WorldInfo>('POST', `/servers/${encodeURIComponent(id)}/world/rules`, { rules }),
  serverSettings: (id: string) =>
    request<ServerSettings>('GET', `/servers/${encodeURIComponent(id)}/settings`),
  updateServerSettings: (id: string, payload: { properties: Record<string, string>; memoryMB: number }) =>
    request<Server>('POST', `/servers/${encodeURIComponent(id)}/settings`, payload),
  power: (id: string, action: 'start' | 'stop' | 'restart') =>
    request<Server>('POST', `/servers/${encodeURIComponent(id)}/power`, { action }),
  command: (id: string, command: string) =>
    request<{ ok: boolean }>('POST', `/servers/${encodeURIComponent(id)}/command`, { command }),
  createServer: (payload: {
    name: string
    core: string
    coreVersion: string
    version: string
    port: number
    memoryMB: number
    javaPath?: string
    acceptEula: boolean
    installId?: string
  }, signal?: AbortSignal) => request<Server>('POST', '/servers', payload, true, signal),
  cancelInstall: (id: string) =>
    request<{ canceling: boolean }>(
      'POST',
      `/installs/${encodeURIComponent(id)}/cancel`,
      {},
    ),

  minecraftVersions: (type: 'release' | 'snapshot') =>
    request<{ versions: string[] }>('GET', `/minecraft/versions?type=${type}`),
  coreVersions: (core: string, mc: string) =>
    request<{ versions: string[] }>(
      'GET',
      `/cores/versions?core=${encodeURIComponent(core)}&mc=${encodeURIComponent(mc)}`,
    ),
  updateDownloadSource: (source: 'official' | 'bmcl') =>
    request<{ source: string }>('POST', '/settings/download', { source }),
  updateProxy: (proxy: { enabled: boolean; type: 'http' | 'socks5'; host: string; port: number }) =>
    request<{ proxy: Meta['proxy']; restartRequired: boolean }>('POST', '/settings/proxy', proxy),

  javaRuntimes: () => request<JavaList>('GET', '/java/runtimes'),
  scanJava: () => request<JavaList>('POST', '/java/scan', {}),
  pickJava: () =>
    request<{ canceled: boolean; runtime?: JavaRuntime }>('POST', '/java/manual/pick', {}),
  recommendJava: (mcVersion: string) =>
    request<JavaRecommendation>(
      'GET',
      `/java/recommend?mc=${encodeURIComponent(mcVersion)}`,
    ),
  downloadJava: (major: number, replace = false) =>
    request<{ jobId: string }>('POST', '/java/download', { major, replace }),
  javaJob: (id: string) =>
    request<{ id: string; major: number; phase: string; downloaded: number; total: number; error?: string; done: boolean }>(
      'GET',
      `/java/jobs/${encodeURIComponent(id)}`,
    ),
  cancelJavaJob: (id: string) =>
    request<{ canceling: boolean }>('POST', `/java/jobs/${encodeURIComponent(id)}/cancel`, {}),
  disableJava: (id: string, disabled: boolean) =>
    request<{ disabled: boolean }>(
      'POST',
      `/java/${encodeURIComponent(id)}/disabled`,
      { disabled },
    ),
  deleteJava: (id: string) =>
    request<{ deleted: boolean }>('DELETE', `/java/${encodeURIComponent(id)}`),

  openExternal: (url: string) =>
    request<{ ok: boolean }>('POST', '/system/open', { url }),

  updateWeb: (payload: { enabled: boolean; listen: string; port: number }) =>
    request<{ restartRequired: boolean }>('POST', '/settings/web', payload),
}

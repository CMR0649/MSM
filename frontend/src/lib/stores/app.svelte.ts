import { api } from '$lib/api/client'
import type { Meta, MetricPoint, Server, ServerStatus, WsEvent } from '$lib/api/types'

type Handler = (event: WsEvent) => void

class AppStore {
  meta = $state<Meta | null>(null)
  servers = $state<Server[]>([])
  wsState = $state<'closed' | 'connecting' | 'open'>('closed')
  ready = $state(false)
  loadingServers = $state(false)

  private socket: WebSocket | null = null
  private handlers = new Set<Handler>()
  private retry = 0
  private retryTimer: number | null = null
  private stopped = true

  async init() {
    await this.refreshMeta()
    if (this.meta?.auth.authenticated) {
      await this.loadServers()
    }
    this.ready = true
  }

  async refreshMeta() {
    this.meta = await api.meta()
  }

  async loadServers() {
    this.loadingServers = true
    try {
      const res = await api.servers()
      this.servers = res.servers
    } finally {
      this.loadingServers = false
    }
  }

  onEvent(handler: Handler): () => void {
    this.handlers.add(handler)
    return () => this.handlers.delete(handler)
  }

  startWS() {
    if (this.socket || !this.meta?.auth.authenticated) return
    this.stopped = false
    this.connect()
  }

  stopWS() {
    this.stopped = true
    if (this.retryTimer) window.clearTimeout(this.retryTimer)
    this.socket?.close()
    this.socket = null
    this.wsState = 'closed'
  }

  private connect() {
    if (this.stopped) return
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    this.wsState = 'connecting'
    const socket = new WebSocket(`${proto}//${location.host}/api/v1/ws`)
    this.socket = socket
    socket.onopen = () => {
      this.retry = 0
      this.wsState = 'open'
    }
    socket.onmessage = (message) => {
      try {
        this.handle(JSON.parse(message.data) as WsEvent)
      } catch {
        /* ignore malformed frames */
      }
    }
    socket.onclose = () => {
      this.socket = null
      this.wsState = 'closed'
      if (this.stopped) return
      this.retry = Math.min(this.retry + 1, 6)
      this.retryTimer = window.setTimeout(() => this.connect(), this.retry * 500)
    }
    socket.onerror = () => socket.close()
  }

  private handle(event: WsEvent) {
    switch (event.type) {
      case 'hello': {
        const data = event.data as { servers?: Server[] }
        if (data?.servers) this.servers = data.servers
        break
      }
      case 'status': {
        const server = this.servers.find((s) => s.id === event.serverId)
        if (server && typeof event.data === 'string') {
          server.status = event.data as ServerStatus
          if (server.status === 'stopped' || server.status === 'starting') {
            server.cpu = 0
            server.memoryUsedMB = 0
            server.playersOnline = 0
            server.tps = 0
          }
        }
        break
      }
      case 'deleted': {
        this.servers = this.servers.filter((server) => server.id !== event.serverId)
        break
      }
      case 'created': {
        const server = event.data as Server
        if (server && !this.servers.some((s) => s.id === server.id)) {
          this.servers = [...this.servers, server]
        }
        break
      }
      case 'metrics': {
        const point = event.data as MetricPoint
        const server = this.servers.find((s) => s.id === event.serverId)
        if (server && point) {
          server.cpu = point.cpu
          server.memoryUsedMB = point.memoryMB
          server.playersOnline = point.players
          server.tps = point.tps
        }
        break
      }
    }
    for (const handler of this.handlers) handler(event)
  }
}

export const app = new AppStore()

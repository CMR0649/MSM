<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import type { ConsoleLine, MetricPoint, Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { app } from '$lib/stores/app.svelte'
  import { navigate } from '$lib/router/router.svelte'
  import { toast } from '$lib/stores/toast.svelte'
  import { copyText, errorMessage, formatUptime } from '$lib/format'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import StatusBadge from '$lib/components/StatusBadge.svelte'
  import Dialog from '$lib/components/Dialog.svelte'
  import MetricCard from '$lib/features/MetricCard.svelte'
  import Chart from '$lib/features/Chart.svelte'
  import ConsoleView from '$lib/features/ConsoleView.svelte'

  let { server }: { server: Server } = $props()

  const ranges = [
    { id: '15m', label: '15 分' },
    { id: '1h', label: '1 时' },
    { id: '6h', label: '6 时' },
    { id: '24h', label: '24 时' },
    { id: '7d', label: '7 天' },
  ]

  let range = $state('1h')
  let points = $state<MetricPoint[]>([])
  let consoleLines = $state<ConsoleLine[]>([])
  let loading = $state(true)
  let loadError = $state('')
  let powerBusy = $state(false)
  let confirmOpen = $state(false)
  let pendingAction = $state<'stop' | 'restart' | null>(null)

  const running = $derived(server.status === 'running')
  const times = $derived(points.map((p) => p.t))
  const cpuSeries = $derived(points.map((p) => p.cpu))
  const memSeries = $derived(
    points.map((p) => (server.memoryLimitMB ? (p.memoryMB / server.memoryLimitMB) * 100 : 0)),
  )
  const playerSeries = $derived(points.map((p) => p.players))
  const tpsSeries = $derived(points.map((p) => p.tps))
  const last = $derived(points.length ? points[points.length - 1] : null)
  const netIn = $derived(last?.netInKB ?? 0)
  const netOut = $derived(last?.netOutKB ?? 0)

  const memoryFoot = $derived(`${(server.memoryLimitMB / 1024).toFixed(0)} GB 上限`)

  onMount(() => {
    void loadMetrics(range)
    void loadConsole()
    const off = app.onEvent((event) => {
      if (event.serverId !== server.id) return
      if (event.type === 'metrics') {
        const point = event.data as MetricPoint
        if (!point) return
        points = [...points, point].slice(-720)
      } else if (event.type === 'console') {
        const line = event.data as ConsoleLine
        if (!line) return
        consoleLines = [...consoleLines, line].slice(-200)
      }
    })
    const tick = window.setInterval(() => {
      if (server.status === 'running') server.uptimeSeconds += 1
    }, 1000)
    return () => {
      off()
      window.clearInterval(tick)
    }
  })

  async function loadMetrics(nextRange: string) {
    loading = true
    loadError = ''
    try {
      const res = await api.metrics(server.id, nextRange)
      points = res.points
    } catch (error) {
      loadError = errorMessage(error)
    } finally {
      loading = false
    }
  }

  async function loadConsole() {
    try {
      const res = await api.console(server.id, 40)
      consoleLines = res.lines
    } catch {
      /* console preview is optional */
    }
  }

  function setRange(next: string) {
    if (next === range) return
    range = next
    untrack(() => void loadMetrics(next))
  }

  async function copyAddress() {
    const ok = await copyText(`${server.address}:${server.port}`)
    if (ok) toast.success('地址已复制')
    else toast.error('复制失败')
  }

  function requestPower(action: 'start' | 'stop' | 'restart') {
    if (action === 'start') {
      void doPower('start')
      return
    }
    pendingAction = action
    confirmOpen = true
  }

  async function doPower(action: 'start' | 'stop' | 'restart') {
    powerBusy = true
    try {
      const updated = await api.power(server.id, action)
      Object.assign(server, updated)
      confirmOpen = false
      toast.success(action === 'start' ? '正在启动服务器' : action === 'stop' ? '正在停止服务器' : '正在重启服务器')
    } catch (error) {
      toast.error(errorMessage(error))
    } finally {
      powerBusy = false
    }
  }
</script>

<div class="dashboard">
  <PageHeader title="仪表盘" description={server.motd || '服务器运行状态与资源监控'}>
    {#if server.status === 'stopped' || server.status === 'error'}
      <Button variant="primary" loading={powerBusy} onclick={() => requestPower('start')}>
        <Icon name="start" size={16} />
        启动
      </Button>
    {:else}
      <Button variant="secondary" loading={powerBusy} onclick={() => requestPower('restart')}>
        <Icon name="restart" size={16} />
        重启
      </Button>
      <Button variant="danger" loading={powerBusy} onclick={() => requestPower('stop')}>
        <Icon name="stop" size={16} />
        停止
      </Button>
    {/if}
  </PageHeader>

  <section class="address card">
    <div class="address-main">
      <span class="caption">连接地址</span>
      <div class="address-line">
        <span class="mono">{server.address}:{server.port}</span>
        <IconButton name="copy" label="复制地址" onclick={copyAddress} />
      </div>
    </div>
    <div class="address-meta">
      <div class="meta-item">
        <span class="caption">核心</span>
        <span>{server.core} {server.version}</span>
      </div>
      <div class="meta-item">
        <span class="caption">运行时长</span>
        <span>{running ? formatUptime(server.uptimeSeconds) : '—'}</span>
      </div>
      <div class="meta-item">
        <span class="caption">状态</span>
        <StatusBadge status={server.status} />
      </div>
    </div>
  </section>

  {#if loadError}
    <div class="error-bar">
      <span>指标加载失败：{loadError}</span>
      <Button size="sm" onclick={() => loadMetrics(range)}>重试</Button>
    </div>
  {/if}

  <section class="metrics">
    <MetricCard
      label="CPU"
      value={running ? server.cpu.toFixed(1) : '—'}
      unit={running ? '%' : ''}
      icon="cpu"
      colorVar="--info"
      series={cpuSeries}
      loading={loading}
    />
    <MetricCard
      label="内存"
      value={running ? (server.memoryUsedMB / 1024).toFixed(1) : '—'}
      unit={running ? 'GB' : ''}
      icon="memory"
      colorVar="--accent"
      series={memSeries}
      footnote={memoryFoot}
      loading={loading}
    />
    <MetricCard
      label="玩家"
      value={running ? String(server.playersOnline) : '—'}
      unit={running ? `/ ${server.playersMax}` : ''}
      icon="players"
      colorVar="--success"
      series={playerSeries}
      footnote="在线玩家"
      loading={loading}
    />
    <MetricCard
      label="TPS"
      value={running ? server.tps.toFixed(2) : '—'}
      unit={running ? 'TPS' : ''}
      icon="speed"
      colorVar={server.tps >= 19 ? '--success' : '--warning'}
      series={tpsSeries}
      footnote="目标 20.0"
      loading={loading}
    />
    <MetricCard
      label="网络"
      value={running ? netIn.toFixed(0) : '—'}
      unit={running ? 'KB/s' : ''}
      icon="network"
      colorVar="--info"
      series={points.map((p) => p.netInKB)}
      footnote={running ? `上传 ${netOut.toFixed(0)} KB/s` : '下载 / 上传'}
      loading={loading}
    />
    <MetricCard
      label="磁盘"
      value="—"
      icon="disk"
      colorVar="--text-3"
      series={[]}
      footnote="管理功能阶段接入"
    />
  </section>

  <section class="charts">
    <div class="chart-card card">
      <div class="chart-head">
        <div>
          <h2>CPU 与内存</h2>
          <p>百分比占用</p>
          <div class="legend">
            <span><i style:background="var(--info)"></i>CPU</span>
            <span><i style:background="var(--accent)"></i>内存</span>
          </div>
        </div>
        <div class="range">
          {#each ranges as item (item.id)}
            <button class:active={range === item.id} onclick={() => setRange(item.id)}>
              {item.label}
            </button>
          {/each}
        </div>
      </div>
      <Chart
        {times}
        series={[
          { label: 'CPU', data: cpuSeries, colorVar: '--info' },
          { label: '内存', data: memSeries, colorVar: '--accent' },
        ]}
        {range}
        height={210}
        yFormat={(value) => `${value.toFixed(0)}%`}
      />
    </div>

    <div class="chart-card card">
      <div class="chart-head">
        <div>
          <h2>玩家与 TPS</h2>
          <p>在线人数与每秒刻数</p>
          <div class="legend">
            <span><i style:background="var(--success)"></i>玩家</span>
            <span><i style:background="var(--warning)"></i>TPS</span>
          </div>
        </div>
        <span class="live" class:on={app.wsState === 'open'}>
          <span class="dot"></span>{app.wsState === 'open' ? '实时' : '已断开'}
        </span>
      </div>
      <Chart
        {times}
        series={[
          { label: '玩家', data: playerSeries, colorVar: '--success' },
          { label: 'TPS', data: tpsSeries, colorVar: '--warning' },
        ]}
        {range}
        height={210}
      />
    </div>
  </section>

  <section class="console-card card">
    <div class="chart-head">
      <div>
        <h2>控制台</h2>
        <p>最近输出</p>
      </div>
      <Button size="sm" variant="subtle" onclick={() => navigate(`/servers/${server.id}/console`)}>
        打开控制台
        <Icon name="arrowRight" size={14} />
      </Button>
    </div>
    <ConsoleView lines={consoleLines.slice(-8)} height="180px" />
  </section>
</div>

<Dialog
  bind:open={confirmOpen}
  title={pendingAction === 'restart' ? '重启服务器？' : '停止服务器？'}
  description={pendingAction === 'restart' ? '服务器会先停止再重新启动，在线玩家将被断开。' : '在线玩家将被断开，未保存的世界数据可能丢失。'}
>
  <p class="dialog-text">
    {pendingAction === 'restart'
      ? '确认重启后，MSM 会向服务器发送重启指令（界面阶段为模拟操作）。'
      : '确认停止后，MSM 会向服务器发送停止指令（界面阶段为模拟操作）。'}
  </p>
  {#snippet footer()}
    <Button variant="subtle" onclick={() => (confirmOpen = false)}>取消</Button>
    <Button
      variant={pendingAction === 'stop' ? 'danger' : 'primary'}
      loading={powerBusy}
      onclick={() => pendingAction && doPower(pendingAction)}
    >
      {pendingAction === 'restart' ? '确认重启' : '确认停止'}
    </Button>
  {/snippet}
</Dialog>

<style>
  .dashboard {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 24px 28px 48px;
    max-width: 1440px;
    width: 100%;
    margin: 0 auto;
  }
  .address {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    padding: 14px 18px;
    flex-wrap: wrap;
  }
  .address-main {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .address-line {
    display: flex;
    align-items: center;
    gap: 2px;
    margin-left: -6px;
  }
  .address-line .mono {
    font-size: 18px;
    font-weight: 500;
    letter-spacing: 0.01em;
  }
  .caption {
    font-size: 11px;
    color: var(--text-3);
  }
  .address-meta {
    display: flex;
    gap: 28px;
    flex-wrap: wrap;
  }
  .meta-item {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 13px;
  }
  .metrics {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: 10px;
  }
  .charts {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .chart-card,
  .console-card {
    padding: 14px 16px 10px;
    min-width: 0;
  }
  .chart-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 8px;
    flex-wrap: wrap;
  }
  .chart-head h2 {
    margin: 0;
    font-size: 14px;
    font-weight: 500;
  }
  .chart-head p {
    margin: 2px 0 0;
    font-size: 11.5px;
    color: var(--text-3);
  }
  .range {
    display: inline-flex;
    padding: 2px;
    background: var(--surface-3);
    border-radius: var(--radius);
  }
  .range button {
    height: 24px;
    padding: 0 8px;
    font-size: 11.5px;
    color: var(--text-2);
    border-radius: 3px;
  }
  .range button.active {
    background: var(--surface);
    color: var(--text);
    box-shadow: var(--shadow-1);
  }
  .legend {
    display: flex;
    gap: 12px;
    margin-top: 5px;
    font-size: 11px;
    color: var(--text-3);
  }
  .legend span {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
  .legend i {
    display: inline-block;
    width: 7px;
    height: 7px;
    border-radius: 2px;
  }
  .live {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 11px;
    color: var(--text-3);
  }
  .live .dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--text-3);
  }
  .live.on {
    color: var(--success);
  }
  .live.on .dot {
    background: var(--success);
  }
  .console-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .error-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 10px 14px;
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
    border-radius: var(--radius);
  }
  .dialog-text {
    margin: 0;
    font-size: 13px;
    color: var(--text-2);
    line-height: 1.7;
  }
  @media (max-width: 1280px) {
    .metrics {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }
  @media (max-width: 1024px) {
    .charts {
      grid-template-columns: 1fr;
    }
    .dashboard {
      padding: 20px 18px 40px;
    }
  }
  @media (max-width: 640px) {
    .metrics {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .address-meta {
      gap: 16px;
    }
    .address-line .mono {
      font-size: 15px;
    }
  }
</style>

<script lang="ts">
  import type { Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { navigate } from '$lib/router/router.svelte'
  import { toast } from '$lib/stores/toast.svelte'
  import { copyText, errorMessage, formatMemory } from '$lib/format'
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import StatusBadge from '$lib/components/StatusBadge.svelte'
  import Spinner from '$lib/components/Spinner.svelte'
  import Dialog from '$lib/components/Dialog.svelte'
  import Button from '$lib/components/Button.svelte'
  import { app } from '$lib/stores/app.svelte'

  let { server }: { server: Server } = $props()
  let busy = $state(false)
  let moreOpen = $state(false)
  let deleteOpen = $state(false)
  let deleting = $state(false)

  const memPercent = $derived(
    server.memoryLimitMB > 0 ? Math.min(100, (server.memoryUsedMB / server.memoryLimitMB) * 100) : 0,
  )
  const cpu = $derived(Math.max(0, Math.min(100, server.cpu)))
  const transitional = $derived(server.status === 'starting' || server.status === 'stopping')

  function open() {
    navigate(`/servers/${encodeURIComponent(server.id)}/dashboard`)
  }

  function onKey(event: KeyboardEvent) {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      open()
    }
  }

  async function power(event: MouseEvent) {
    event.stopPropagation()
    if (busy || transitional) return
    const action = server.status === 'running' ? 'stop' : 'start'
    busy = true
    try {
      const updated = await api.power(server.id, action)
      Object.assign(server, updated)
      toast.success(action === 'start' ? '已发送启动指令' : '已发送停止指令')
    } catch (error) {
      toast.error(errorMessage(error))
    } finally {
      busy = false
    }
  }

  function openMore(event: MouseEvent) {
    event.stopPropagation()
    moreOpen = true
  }

  async function openFolder() {
    try {
      await api.openFolder(server.id)
      moreOpen = false
    } catch (error) {
      toast.error(errorMessage(error))
    }
  }

  function exportServer() {
    moreOpen = false
    const link = document.createElement('a')
    link.href = `/api/v1/servers/${encodeURIComponent(server.id)}/export`
    link.download = `${server.name}-server.zip`
    link.click()
  }

  async function remove() {
    deleting = true
    try {
      await api.deleteServer(server.id)
      app.servers = app.servers.filter((item) => item.id !== server.id)
      deleteOpen = false
      toast.success('服务器已删除')
    } catch (error) {
      toast.error(errorMessage(error))
    } finally {
      deleting = false
    }
  }

  async function copy(event: MouseEvent) {
    event.stopPropagation()
    const ok = await copyText(`${server.address}:${server.port}`)
    if (ok) toast.success('地址已复制')
    else toast.error('复制失败')
  }
</script>

<div class="row" role="link" tabindex="0" onclick={open} onkeydown={onKey} aria-label={server.name}>
  <div class="identity">
    <StatusBadge status={server.status} compact />
    <div class="names">
      <span class="name">{server.name}</span>
      <span class="sub">{server.core}{server.coreVersion && server.coreVersion !== server.version ? ` ${server.coreVersion}` : ''} · {server.version}</span>
    </div>
  </div>

  <button class="address" onclick={copy} title="复制地址">
    <span class="mono">{server.address}:{server.port}</span>
    <Icon name="copy" size={14} />
  </button>

  <div class="players">
    <span class="value">{server.playersOnline}<span class="of"> / {server.playersMax}</span></span>
    <span class="sub">玩家</span>
  </div>

  <div class="usage">
    <div class="meter">
      <span class="meter-label">CPU</span>
      <span class="bar"><span class="fill cpu" style:width="{cpu}%"></span></span>
      <span class="meter-value">{server.status === 'stopped' ? '—' : cpu.toFixed(0) + '%'}</span>
    </div>
    <div class="meter">
      <span class="meter-label">内存</span>
      <span class="bar"><span class="fill mem" style:width="{memPercent}%"></span></span>
      <span class="meter-value">
        {server.status === 'stopped' ? '—' : formatMemory(server.memoryUsedMB)}
      </span>
    </div>
  </div>

  <div class="actions">
    <button
      class="power"
      class:running={server.status === 'running'}
      onclick={power}
      disabled={busy || transitional}
      title={server.status === 'running' ? '停止' : '启动'}
    >
      {#if busy || transitional}
        <Spinner size={13} />
      {:else}
        <Icon name={server.status === 'running' ? 'stop' : 'start'} size={14} />
      {/if}
      <span>{server.status === 'running' ? '停止' : '启动'}</span>
    </button>
    <IconButton name="more" label="更多" size={16} onclick={openMore} />
  </div>
</div>

<Dialog bind:open={moreOpen} title={server.name} width={420}>
  <div class="more-list">
    {#if app.meta?.shell === 'desktop'}
      <button class="more-item" onclick={openFolder}>
        <Icon name="folder" size={17} />
        打开服务器文件夹
      </button>
    {/if}
    <button class="more-item" onclick={exportServer}>
      <Icon name="download" size={17} />
      导出服务器
    </button>
    <button class="more-item danger" onclick={() => { moreOpen = false; deleteOpen = true }}>
      <Icon name="delete" size={17} />
      删除服务器
    </button>
  </div>
</Dialog>

<Dialog bind:open={deleteOpen} title="删除服务器">
  <p class="dialog-text">
    将删除 <strong>{server.name}</strong> 及服务器目录中的所有文件，此操作不可恢复。
  </p>
  {#snippet footer()}
    <Button variant="subtle" onclick={() => (deleteOpen = false)}>取消</Button>
    <Button variant="danger" loading={deleting} onclick={remove}>删除</Button>
  {/snippet}
</Dialog>

<style>
  .row {
    display: grid;
    grid-template-columns: minmax(190px, 1.5fr) minmax(150px, 1fr) 92px minmax(150px, 1.1fr) auto;
    align-items: center;
    gap: 14px;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border);
    cursor: pointer;
    transition: background-color var(--motion-fast) var(--ease-enter);
  }
  .row:last-child {
    border-bottom: none;
  }
  .row:hover {
    background: var(--surface-2);
  }
  .identity {
    display: flex;
    align-items: center;
    gap: 11px;
    min-width: 0;
  }
  .names {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .name {
    font-size: 14px;
    font-weight: 500;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sub {
    font-size: 12px;
    color: var(--text-3);
    white-space: nowrap;
  }
  .address {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    padding: 3px 6px;
    margin-left: -6px;
    color: var(--text-2);
    border-radius: 3px;
    font-size: 12.5px;
  }
  .address span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .address:hover {
    color: var(--text);
    background: var(--surface-3);
  }
  .players {
    display: flex;
    flex-direction: column;
  }
  .value {
    font-size: 14px;
  }
  .of {
    color: var(--text-3);
    font-size: 12px;
  }
  .usage {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .meter {
    display: grid;
    grid-template-columns: 30px 1fr 52px;
    align-items: center;
    gap: 6px;
    font-size: 11px;
    color: var(--text-3);
  }
  .bar {
    height: 4px;
    overflow: hidden;
    background: var(--surface-3);
    border-radius: 2px;
  }
  .fill {
    display: block;
    height: 100%;
    border-radius: 2px;
    transition: width var(--motion-slow) var(--ease-enter);
  }
  .fill.cpu {
    background: var(--info);
  }
  .fill.mem {
    background: var(--accent);
  }
  .meter-value {
    text-align: right;
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--text-2);
  }
  .more-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .more-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 10px;
    border-radius: var(--radius);
    color: var(--text);
    text-align: left;
    font-size: 13px;
  }
  .more-item:hover {
    background: var(--surface-3);
  }
  .more-item.danger {
    color: var(--danger);
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 4px;
    justify-content: flex-end;
  }
  .power {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 28px;
    padding: 0 10px;
    font-size: 12.5px;
    color: var(--text);
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius);
  }
  .power:hover:not(:disabled) {
    background: var(--surface-2);
  }
  .power.running:hover:not(:disabled) {
    color: var(--danger);
    border-color: color-mix(in srgb, var(--danger) 45%, var(--border-strong));
  }
  .power:disabled {
    opacity: 0.6;
    cursor: default;
  }
  @media (max-width: 1120px) {
    .row {
      grid-template-columns: minmax(170px, 1.4fr) minmax(140px, 1fr) 88px auto;
    }
    .usage {
      display: none;
    }
  }
  @media (max-width: 820px) {
    .row {
      grid-template-columns: 1fr auto;
      gap: 8px 10px;
      padding: 14px 16px;
    }
    .address {
      grid-column: 1 / -1;
      margin-left: 0;
      padding-left: 0;
    }
    .players {
      display: none;
    }
    .actions {
      grid-column: 2;
      grid-row: 1;
    }
    .identity {
      grid-column: 1;
    }
  }
  @media (max-width: 520px) {
    .power span {
      display: none;
    }
    .power {
      width: 30px;
      padding: 0;
      justify-content: center;
    }
  }
</style>

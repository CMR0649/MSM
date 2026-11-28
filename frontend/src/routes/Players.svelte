<script lang="ts">
  import { onMount } from 'svelte'
  import type { PlayerInfo, Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { app } from '$lib/stores/app.svelte'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import Spinner from '$lib/components/Spinner.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Dialog from '$lib/components/Dialog.svelte'

  let { server }: { server: Server } = $props()
  let players = $state<PlayerInfo[]>([])
  let loading = $state(true)
  let error = $state('')
  let busy = $state('')
  let moreTarget = $state<PlayerInfo | null>(null)
  let moreOpen = $state(false)
  let modeTarget = $state<PlayerInfo | null>(null)
  let modeOpen = $state(false)

  const gameModes = [
    { value: 'survival', label: '生存' },
    { value: 'creative', label: '创造' },
    { value: 'adventure', label: '冒险' },
    { value: 'spectator', label: '旁观' },
  ]

  onMount(() => {
    void load()
    const timer = window.setInterval(() => void load(true), 5000)
    const off = app.onEvent((event) => {
      if (event.type !== 'console' || event.serverId !== server.id) return
      const text = (event.data as { text?: string })?.text ?? ''
      if (text.includes('joined the game') || text.includes('left the game')) void load(true)
    })
    return () => {
      window.clearInterval(timer)
      off()
    }
  })

  async function load(silent = false) {
    if (!silent) loading = true
    error = ''
    try {
      const res = await api.players(server.id)
      players = res.players ?? []
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  async function act(player: PlayerInfo, action: 'op' | 'deop' | 'ban' | 'unban' | 'kill') {
    busy = player.name + action
    try {
      await api.playerAction(server.id, player.name, action)
      await new Promise((resolve) => setTimeout(resolve, 250))
      moreOpen = false
      moreTarget = null
      await load(true)
      toast.success('操作已执行')
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      busy = ''
    }
  }

  async function setMode(mode: string) {
    if (!modeTarget) return
    busy = modeTarget.name + 'gamemode'
    try {
      await api.playerAction(server.id, modeTarget.name, 'gamemode', mode)
      await new Promise((resolve) => setTimeout(resolve, 250))
      modeOpen = false
      modeTarget = null
      moreOpen = false
      await load(true)
      toast.success('游戏模式已修改')
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      busy = ''
    }
  }

  function openMore(player: PlayerInfo) {
    moreTarget = player
    moreOpen = true
  }

  function openMode() {
    if (!moreTarget) return
    modeTarget = moreTarget
    moreOpen = false
    modeOpen = true
  }
</script>

<div class="players">
  <PageHeader title="玩家">
    <span class="count">{players.filter((player) => player.online).length} 在线 / {players.length} 总计</span>
  </PageHeader>

  {#if error}
    <div class="error">{error}</div>
  {/if}

  {#if loading && players.length === 0}
    <div class="loading"><Spinner size={18} /> 正在读取玩家…</div>
  {:else if players.length === 0}
    <div class="card"><EmptyState icon="players" title="没有玩家记录" /></div>
  {:else}
    <div class="card list">
      <div class="head">
        <span>玩家</span><span>状态</span><span>权限</span><span></span>
      </div>
      {#each players as player (player.name)}
        <div class="row">
          <div class="who">
            <span class="avatar">{player.name.slice(0, 1)}</span>
            <span>{player.name}</span>
          </div>
          <span class="state" class:online={player.online}>
            {player.online ? '在线' : '离线'}
          </span>
          <span class="tags">
            {#if player.op}<span class="tag">管理员</span>{/if}
            {#if player.banned}<span class="tag danger">已封禁</span>{/if}
            {#if !player.op && !player.banned}<span class="muted">—</span>{/if}
          </span>
          <IconButton name="more" label="更多" size={16} onclick={() => openMore(player)} />
        </div>
      {/each}
    </div>
  {/if}
</div>

<Dialog bind:open={moreOpen} title={moreTarget?.name ?? '玩家'} width={420}>
  {#if moreTarget}
    <div class="more-list">
      <button class="more-item" disabled={!!busy} onclick={() => moreTarget && act(moreTarget, moreTarget.op ? 'deop' : 'op')}>
        <Icon name="shield" size={17} />
        {moreTarget.op ? '移除管理员权限' : '设为管理员'}
      </button>
      <button class="more-item" disabled={!!busy} onclick={() => moreTarget && act(moreTarget, moreTarget.banned ? 'unban' : 'ban')}>
        <Icon name={moreTarget.banned ? 'unlock' : 'lock'} size={17} />
        {moreTarget.banned ? '解除封禁' : '封禁'}
      </button>
      <button class="more-item" disabled={!moreTarget.online || !!busy} onclick={openMode}>
        <Icon name="restart" size={17} />
        更改游戏模式
      </button>
      <button
        class="more-item danger"
        disabled={!moreTarget.online || !!busy}
        onclick={() => moreTarget && act(moreTarget, 'kill')}
      >
        <Icon name="toxins" size={17} />
        杀死该玩家
      </button>
    </div>
  {/if}
</Dialog>

<Dialog bind:open={modeOpen} title="更改游戏模式" width={420}>
  <div class="more-list">
    {#each gameModes as mode (mode.value)}
      <button class="more-item" disabled={!!busy} onclick={() => setMode(mode.value)}>{mode.label}</button>
    {/each}
  </div>
</Dialog>

<style>
  .players {
    max-width: 1000px;
    margin: 0 auto;
    padding: 24px 28px 40px;
  }
  .count {
    color: var(--text-3);
    font-size: 12px;
  }
  .list {
    overflow: hidden;
  }
  .head,
  .row {
    display: grid;
    grid-template-columns: 1fr 80px 1fr 36px;
    align-items: center;
    gap: 12px;
    padding: 10px 16px;
  }
  .head {
    color: var(--text-3);
    background: var(--surface-2);
    border-bottom: 1px solid var(--border);
    font-size: 11px;
  }
  .row {
    border-bottom: 1px solid var(--border);
    font-size: 13px;
  }
  .row:last-child {
    border-bottom: none;
  }
  .who {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    color: var(--accent);
    background: var(--accent-subtle);
    border-radius: 4px;
    font-size: 12px;
  }
  .state {
    color: var(--text-3);
    font-size: 12px;
  }
  .state.online {
    color: var(--success);
  }
  .tags {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .tag {
    padding: 2px 7px;
    color: var(--accent);
    background: var(--accent-subtle);
    border-radius: 999px;
    font-size: 11px;
  }
  .tag.danger {
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 10%, var(--surface));
  }
  .loading {
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 24px;
    color: var(--text-3);
    font-size: 13px;
  }
  .error {
    margin-bottom: 12px;
    padding: 10px 12px;
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
    border-radius: var(--radius);
    font-size: 12.5px;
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
    color: var(--text);
    text-align: left;
    border-radius: var(--radius);
    font-size: 13px;
  }
  .more-item:hover:not(:disabled) {
    background: var(--surface-3);
  }
  .more-item:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .more-item.danger {
    color: var(--danger);
  }
  @media (max-width: 760px) {
    .players {
      padding: 16px 14px 32px;
    }
    .head,
    .row {
      grid-template-columns: 1fr 70px 1fr 36px;
    }
  }
</style>

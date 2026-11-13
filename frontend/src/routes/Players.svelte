<script lang="ts">
  import type { Server } from '$lib/api/types'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import { toast } from '$lib/stores/toast.svelte'

  let { server }: { server: Server } = $props()

  const sample = ['Steve', 'Alex', 'Notch', 'Dinnerbone', 'Herobrine']
  const players = $derived(
    Array.from({ length: Math.min(server.playersOnline, sample.length) }, (_, index) => ({
      name: sample[index] ?? `Player${index}`,
      ping: 12 + index * 17,
      mode: index % 3 === 0 ? '生存' : index % 3 === 1 ? '创造' : '冒险',
    })),
  )

  function later() {
    toast.show('玩家管理将在管理功能阶段接入')
  }
</script>

<div class="players">
  <PageHeader title="玩家" description={`${server.name} 的在线玩家（界面预览数据）`}>
    <Button size="sm" variant="secondary" onclick={later}>
      <Icon name="user" size={15} />
      白名单
    </Button>
  </PageHeader>

  {#if players.length === 0}
    <div class="card">
      <EmptyState icon="players" title="没有在线玩家" description="服务器启动后，进入游戏的玩家会显示在这里。" />
    </div>
  {:else}
    <div class="card">
      <div class="head">
        <span>玩家</span><span>模式</span><span>延迟</span><span></span>
      </div>
      {#each players as player (player.name)}
        <div class="row">
          <div class="who">
            <span class="avatar">{player.name.slice(0, 1)}</span>
            <span>{player.name}</span>
          </div>
          <span class="muted">{player.mode}</span>
          <span class="ping mono">{player.ping} ms</span>
          <button class="link" onclick={later}>管理</button>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .players {
    padding: 24px 28px 40px;
    max-width: 1000px;
    margin: 0 auto;
  }
  .head,
  .row {
    display: grid;
    grid-template-columns: 1fr 100px 100px 64px;
    align-items: center;
    gap: 12px;
    padding: 10px 16px;
  }
  .head {
    font-size: 11px;
    color: var(--text-3);
    background: var(--surface-2);
    border-bottom: 1px solid var(--border);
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
    font-size: 12px;
    color: var(--accent);
    background: var(--accent-subtle);
    border-radius: 4px;
  }
  .ping {
    color: var(--text-2);
    font-size: 12px;
  }
  .link {
    color: var(--accent);
    font-size: 12px;
    text-align: right;
  }
  .link:hover {
    text-decoration: underline;
  }
  @media (max-width: 760px) {
    .players {
      padding: 16px 14px 32px;
    }
    .head,
    .row {
      grid-template-columns: 1fr 70px 60px;
    }
    .head span:nth-child(2),
    .row > .muted {
      display: none;
    }
    .head span:last-child,
    .row .link {
      display: none;
    }
  }
</style>

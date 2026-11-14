<script lang="ts">
  import { onMount } from 'svelte'
  import type { Server } from '$lib/api/types'
  import { app } from '$lib/stores/app.svelte'
  import { api } from '$lib/api/client'
  import { navigate } from '$lib/router/router.svelte'
  import ServerSidebar from '$lib/features/ServerSidebar.svelte'
  import Dashboard from './Dashboard.svelte'
  import Console from './Console.svelte'
  import Logs from './Logs.svelte'
  import Players from './Players.svelte'
  import PlaceholderPage from '$lib/features/PlaceholderPage.svelte'
  import ServerSettings from './ServerSettings.svelte'
  import World from './World.svelte'
  import Files from './Files.svelte'
  import Mods from './Mods.svelte'
  import Backups from './Backups.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Button from '$lib/components/Button.svelte'
  import Skeleton from '$lib/components/Skeleton.svelte'

  let { id, page }: { id: string; page: string } = $props()

  let collapsed = $state(localStorage.getItem('msm-sidebar-collapsed') === '1')
  let loading = $state(false)
  let missing = $state(false)

  const server = $derived(app.servers.find((item) => item.id === id) ?? null)

  $effect(() => {
    localStorage.setItem('msm-sidebar-collapsed', collapsed ? '1' : '0')
  })

  onMount(async () => {
    if (server) return
    loading = true
    try {
      const found = await api.server(id)
      app.servers = [...app.servers.filter((item) => item.id !== id), found]
    } catch {
      missing = true
    } finally {
      loading = false
    }
  })

  const placeholders: Record<
    string,
    { title: string; icon: 'files' | 'worlds' | 'backups' | 'mods' }
  > = {
  }

  const placeholder = $derived(placeholders[page] ?? null)
</script>

<div class="shell">
  {#if server}
    <ServerSidebar {server} {page} bind:collapsed />
  {:else}
    <div class="sidebar-skeleton">
      <Skeleton width="32px" height="32px" radius="6px" />
      <Skeleton width="120px" height="13px" />
    </div>
  {/if}

  <main class="main" class:console={page === 'console'}>
    {#if server}
      {#if page === 'dashboard'}
        <Dashboard {server} />
      {:else if page === 'console'}
        <Console {server} />
      {:else if page === 'logs'}
        <Logs {server} />
      {:else if page === 'players'}
        <Players {server} />
      {:else if page === 'settings'}
        <ServerSettings {server} />
      {:else if page === 'worlds'}
        <World {server} />
      {:else if page === 'files'}
        <Files {server} />
      {:else if page === 'mods'}
        <Mods {server} />
      {:else if page === 'backups'}
        <Backups {server} />
      {:else if placeholder}
        <PlaceholderPage title={placeholder.title} icon={placeholder.icon} />
      {:else}
        <div class="missing">
          <EmptyState icon="error" title="页面不存在">
            <Button variant="primary" onclick={() => navigate(`/servers/${server.id}/dashboard`)}>
              返回仪表盘
            </Button>
          </EmptyState>
        </div>
      {/if}
    {:else if loading}
      <div class="loading">
        <Skeleton width="220px" height="24px" />
        <Skeleton width="100%" height="120px" radius="6px" />
        <Skeleton width="100%" height="240px" radius="6px" />
      </div>
    {:else}
      <div class="missing">
        <EmptyState icon="error" title={missing ? '找不到服务器' : '正在加载'}>
          <Button variant="primary" onclick={() => navigate('/')}>返回主页</Button>
        </EmptyState>
      </div>
    {/if}
  </main>
</div>

<style>
  .shell {
    display: flex;
    height: 100%;
    overflow: hidden;
  }
  .main {
    flex: 1;
    min-width: 0;
    overflow: auto;
  }
  .main.console {
    overflow: hidden;
  }
  .sidebar-skeleton {
    display: flex;
    flex-direction: column;
    gap: 12px;
    width: var(--sidebar-width);
    padding: 20px 14px;
    border-right: 1px solid var(--border);
  }
  .loading {
    display: flex;
    flex-direction: column;
    gap: 14px;
    padding: 28px;
  }
  .missing {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    padding: 24px;
  }
  @media (max-width: 760px) {
    .sidebar-skeleton {
      width: 56px;
    }
  }
</style>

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
    { title: string; description: string; icon: 'files' | 'worlds' | 'backups' | 'core' | 'mods'; planned: string[] }
  > = {
    files: {
      title: '文件',
      description: '浏览与编辑服务器目录',
      icon: 'files',
      planned: ['目录树与文件列表', '文本编辑器', '上传与下载', '压缩包解压'],
    },
    worlds: {
      title: '世界',
      description: '管理世界与维度',
      icon: 'worlds',
      planned: ['世界列表', '种子与难度', '世界备份', '导入与导出'],
    },
    backups: {
      title: '备份',
      description: '定时与手动备份',
      icon: 'backups',
      planned: ['手动备份', '定时策略', '保留数量', '恢复与下载'],
    },
    core: {
      title: '服务器核心',
      description: '切换核心与版本',
      icon: 'core',
      planned: ['核心列表', '版本切换', '构建号选择', '启动参数'],
    },
    mods: {
      title: '模组 / 插件',
      description: '管理模组与插件',
      icon: 'mods',
      planned: ['已安装列表', '启用与禁用', '导入文件', '依赖检查'],
    },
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
      {:else if placeholder}
        <PlaceholderPage
          title={placeholder.title}
          description={`${placeholder.description} · ${server.name}`}
          icon={placeholder.icon}
          planned={placeholder.planned}
        />
      {:else}
        <div class="missing">
          <EmptyState icon="error" title="页面不存在" description="链接可能已失效。">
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
        <EmptyState
          icon="error"
          title={missing ? '找不到服务器' : '正在加载'}
          description={missing ? '它可能已被删除，或链接不正确。' : '正在读取服务器信息…'}
        >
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

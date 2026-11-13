<script lang="ts">
  import type { Server } from '$lib/api/types'
  import type { IconName } from '$lib/icons'
  import Icon from '$lib/components/Icon.svelte'
  import StatusBadge from '$lib/components/StatusBadge.svelte'
  import { navigate } from '$lib/router/router.svelte'

  let {
    server,
    page,
    collapsed = $bindable(false),
  }: { server: Server; page: string; collapsed?: boolean } = $props()

  const items: { key: string; label: string; icon: IconName }[] = [
    { key: 'dashboard', label: '仪表盘', icon: 'dashboard' },
    { key: 'console', label: '控制台', icon: 'terminal' },
    { key: 'logs', label: '日志', icon: 'logs' },
    { key: 'players', label: '玩家', icon: 'players' },
    { key: 'files', label: '文件', icon: 'files' },
    { key: 'worlds', label: '世界', icon: 'worlds' },
    { key: 'backups', label: '备份', icon: 'backups' },
    { key: 'core', label: '服务器核心', icon: 'core' },
    { key: 'mods', label: '模组 / 插件', icon: 'mods' },
  ]

  function go(key: string) {
    navigate(`/servers/${encodeURIComponent(server.id)}/${key}`)
  }
</script>

<aside class="sidebar" class:collapsed aria-label="服务器导航">
  <div class="server">
    <span class="avatar">{server.name.slice(0, 1)}</span>
    {#if !collapsed}
      <span class="server-meta">
        <span class="server-name" title={server.name}>{server.name}</span>
        <StatusBadge status={server.status} />
      </span>
    {/if}
  </div>

  <nav class="nav">
    <button class="item home" title="主页" onclick={() => navigate('/')}>
      <Icon name="home" size={19} />
      {#if !collapsed}<span class="label">主页</span>{/if}
    </button>
    <div class="divider"></div>
    {#each items as item (item.key)}
      <button
        class="item"
        class:active={page === item.key}
        title={item.label}
        onclick={() => go(item.key)}
      >
        <Icon name={item.icon} size={19} />
        {#if !collapsed}<span class="label">{item.label}</span>{/if}
      </button>
    {/each}
  </nav>

  <div class="bottom">
    <button class="item" title="设置" onclick={() => navigate('/settings')}>
      <Icon name="settings" size={19} />
      {#if !collapsed}<span class="label">设置</span>{/if}
    </button>
    <button class="item collapse" title={collapsed ? '展开侧栏' : '收起侧栏'} onclick={() => (collapsed = !collapsed)}>
      <Icon name={collapsed ? 'expand' : 'collapse'} size={18} />
      {#if !collapsed}<span class="label">收起</span>{/if}
    </button>
  </div>
</aside>

<style>
  .sidebar {
    display: flex;
    flex-direction: column;
    width: var(--sidebar-width);
    height: 100%;
    flex: none;
    background: var(--sidebar-bg);
    backdrop-filter: blur(30px) saturate(125%);
    border-right: 1px solid var(--border);
    transition: width var(--motion-slow) var(--ease-enter);
    overflow: hidden;
  }
  .sidebar.collapsed {
    width: 64px;
  }
  .server {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 16px 14px 12px;
    min-height: 64px;
  }
  .avatar {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    font-size: 14px;
    font-weight: 500;
    color: var(--accent);
    background: var(--accent-subtle);
    border-radius: 6px;
  }
  .server-meta {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .server-name {
    font-size: 13.5px;
    font-weight: 500;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .nav {
    display: flex;
    flex-direction: column;
    gap: 1px;
    padding: 4px 8px;
    overflow-y: auto;
    flex: 1;
  }
  .divider {
    height: 1px;
    margin: 6px 6px;
    background: var(--border);
  }
  .item {
    display: flex;
    align-items: center;
    gap: 11px;
    height: 34px;
    padding: 0 9px;
    color: var(--text-2);
    border-radius: var(--radius);
    font-size: 13.5px;
    text-align: left;
    transition:
      background-color var(--motion-fast) var(--ease-enter),
      color var(--motion-fast) var(--ease-enter);
    position: relative;
  }
  .item:hover {
    background: color-mix(in srgb, var(--text) 6%, transparent);
    color: var(--text);
  }
  .item.active {
    background: var(--accent-subtle);
    color: var(--accent);
    font-weight: 500;
  }
  .item.active::before {
    content: '';
    position: absolute;
    left: -8px;
    top: 8px;
    bottom: 8px;
    width: 3px;
    border-radius: 0 2px 2px 0;
    background: var(--accent);
  }
  .label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .home {
    margin-bottom: 2px;
  }
  .bottom {
    padding: 8px;
    border-top: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 1px;
  }
  .collapsed .item {
    justify-content: center;
    padding: 0;
  }
  @media (max-width: 760px) {
    .sidebar,
    .sidebar.collapsed {
      width: 56px;
    }
    .server-meta,
    .label {
      display: none;
    }
    .item {
      justify-content: center;
      padding: 0;
    }
  }
</style>

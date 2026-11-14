<script lang="ts">
  import { onMount } from 'svelte'
  import type { Server } from '$lib/api/types'
  import { app } from '$lib/stores/app.svelte'
  import { api } from '$lib/api/client'
  import { toast } from '$lib/stores/toast.svelte'
  import { errorMessage } from '$lib/format'
  import TopBar from '$lib/features/TopBar.svelte'
  import ServerListItem from '$lib/features/ServerListItem.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import Skeleton from '$lib/components/Skeleton.svelte'
  import Spinner from '$lib/components/Spinner.svelte'
  import CreateServerDialog from '$lib/features/CreateServerDialog.svelte'

  let query = $state('')
  let createOpen = $state(false)
  let loading = $state(true)
  let loadError = $state('')
  let importInput: HTMLInputElement | null = $state(null)
  let importing = $state(false)

  const filtered = $derived(
    app.servers.filter((server) => {
      const q = query.trim().toLowerCase()
      if (!q) return true
      return (
        server.name.toLowerCase().includes(q) ||
        `${server.address}:${server.port}`.toLowerCase().includes(q) ||
        `${server.core} ${server.version}`.toLowerCase().includes(q)
      )
    }),
  )

  onMount(async () => {
    if (app.servers.length) {
      loading = false
      return
    }
    await load()
  })

  async function load() {
    loading = true
    loadError = ''
    try {
      const res = await api.servers()
      app.servers = res.servers
    } catch (error) {
      loadError = errorMessage(error)
    } finally {
      loading = false
    }
  }

  function openCreate() {
    createOpen = true
  }

  function onCreated(server: Server) {
    if (!app.servers.some((item) => item.id === server.id)) {
      app.servers = [...app.servers, server]
    }
    toast.success(`已创建「${server.name}」`)
  }

  async function importServer(file: File) {
    importing = true
    loadError = ''
    try {
      const server = await api.importServer(file)
      if (!app.servers.some((item) => item.id === server.id)) {
        app.servers = [...app.servers, server]
      }
      toast.success(`已导入「${server.name}」`)
    } catch (error) {
      toast.error(errorMessage(error))
    } finally {
      importing = false
    }
  }
</script>

<div class="page">
  <TopBar bind:query onCreate={openCreate} />

  <main class="content">
    <div class="heading">
      <div>
        <h1>服务器</h1>
      </div>
      <div class="heading-actions">
        <input
          bind:this={importInput}
          class="file-input"
          type="file"
          accept=".zip"
          onchange={(event) => {
            const file = event.currentTarget.files?.[0]
            event.currentTarget.value = ''
            if (file) void importServer(file)
          }}
        />
        <Button variant="secondary" size="sm" onclick={() => importInput?.click()} disabled={importing}>
          {#if importing}<Spinner size={13} />{:else}<Icon name="afferentFour" size={14} />{/if}
          导入服务器
        </Button>
        <span class="count">{app.servers.length} 个服务器</span>
      </div>
    </div>

    {#if loadError}
      <div class="error-bar">
        <span>加载失败：{loadError}</span>
        <Button size="sm" variant="secondary" onclick={load}>重试</Button>
      </div>
    {:else if loading}
      <div class="list card">
        {#each Array(4) as _, i (i)}
          <div class="skeleton-row">
            <Skeleton width="32px" height="32px" radius="8px" />
            <div class="skeleton-lines">
              <Skeleton width="140px" height="13px" />
              <Skeleton width="90px" height="11px" />
            </div>
            <Skeleton width="180px" height="12px" />
            <Skeleton width="120px" height="12px" />
          </div>
        {/each}
      </div>
    {:else if app.servers.length === 0}
      <div class="list card">
        <EmptyState icon="server" title="还没有服务器">
          <div class="empty-actions">
            <Button variant="primary" onclick={openCreate}>
              <Icon name="plus" size={16} />
              新建服务器
            </Button>
            <Button variant="secondary" onclick={() => importInput?.click()}>
              <Icon name="afferentFour" size={16} />
              导入服务器
            </Button>
          </div>
        </EmptyState>
      </div>
    {:else if filtered.length === 0}
      <div class="list card">
        <EmptyState icon="search" title="没有匹配的服务器" />
      </div>
    {:else}
      <div class="list card">
        <div class="list-head" aria-hidden="true">
          <span>服务器</span>
          <span>地址</span>
          <span>玩家</span>
          <span>资源</span>
          <span></span>
        </div>
        {#each filtered as server (server.id)}
          <ServerListItem {server} />
        {/each}
      </div>
    {/if}

  </main>
</div>

<CreateServerDialog bind:open={createOpen} oncreated={onCreated} />

<style>
  .page {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow: hidden;
  }
  .content {
    flex: 1;
    overflow: auto;
    padding: 28px 32px 48px;
    max-width: 1280px;
    width: 100%;
    margin: 0 auto;
  }
  .heading {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 18px;
  }
  h1 {
    margin: 0;
    font-size: 24px;
    font-weight: 500;
    letter-spacing: -0.01em;
  }
  .heading-actions {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .file-input {
    display: none;
  }
  .empty-actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .count {
    font-size: 12px;
    color: var(--text-3);
    padding-bottom: 3px;
    white-space: nowrap;
  }
  .list {
    overflow: hidden;
  }
  .list-head {
    display: grid;
    grid-template-columns: minmax(190px, 1.5fr) minmax(150px, 1fr) 92px minmax(150px, 1.1fr) auto;
    gap: 14px;
    padding: 9px 16px;
    font-size: 11px;
    color: var(--text-3);
    background: var(--surface-2);
    border-bottom: 1px solid var(--border);
  }
  .skeleton-row {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 14px 16px;
    border-bottom: 1px solid var(--border);
  }
  .skeleton-lines {
    display: flex;
    flex-direction: column;
    gap: 6px;
    flex: 1;
  }
  .error-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 16px;
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
    border-radius: var(--radius);
  }
  @media (max-width: 1120px) {
    .list-head {
      grid-template-columns: minmax(170px, 1.4fr) minmax(140px, 1fr) 88px auto;
    }
    .list-head span:nth-child(4) {
      display: none;
    }
  }
  @media (max-width: 820px) {
    .list-head {
      display: none;
    }
    .content {
      padding: 20px 14px 40px;
    }
    .heading {
      align-items: flex-start;
      flex-direction: column;
      gap: 4px;
    }
  }
</style>

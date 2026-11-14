<script lang="ts">
  import { onMount } from 'svelte'
  import type { FileEntry, Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { errorMessage } from '$lib/format'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import Spinner from '$lib/components/Spinner.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'

  let { server }: { server: Server } = $props()
  let path = $state('')
  let entries = $state<FileEntry[]>([])
  let loading = $state(true)
  let error = $state('')

  const parts = $derived(path ? path.split('/') : [])

  onMount(() => void load(''))

  async function load(next: string) {
    loading = true
    error = ''
    try {
      const res = await api.files(server.id, next)
      entries = res.entries ?? []
      path = next
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  function open(entry: FileEntry) {
    if (entry.dir) void load(entry.path)
    else download(entry)
  }

  function download(entry: FileEntry) {
    const url = `/api/v1/servers/${encodeURIComponent(server.id)}/files/download?path=${encodeURIComponent(entry.path)}`
    const link = document.createElement('a')
    link.href = url
    link.download = entry.name
    link.click()
  }

  function formatSize(bytes: number) {
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    if (bytes < 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1)} MB`
    return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
  }
</script>

<div class="files-page">
  <PageHeader title="文件">
    <Button variant="secondary" size="sm" onclick={() => load(path)} disabled={loading}>
      刷新
    </Button>
  </PageHeader>

  <div class="crumbs">
    <button onclick={() => load('')}>服务器目录</button>
    {#each parts as part, index (index)}
      <span>/</span>
      <button onclick={() => load(parts.slice(0, index + 1).join('/'))}>{part}</button>
    {/each}
  </div>

  {#if error}
    <div class="error">{error}</div>
  {:else if loading}
    <div class="loading"><Spinner size={18} /> 正在读取目录…</div>
  {:else if entries.length === 0}
    <div class="card"><EmptyState icon="files" title="空目录" /></div>
  {:else}
    <div class="card list">
      {#each entries as entry (entry.path)}
        <button class="row" onclick={() => open(entry)}>
          <Icon name={entry.dir ? 'folderOpen' : 'fileHash'} size={18} />
          <span class="name">{entry.name}</span>
          <span class="meta">{entry.dir ? '目录' : formatSize(entry.size)}</span>
          <Icon name={entry.dir ? 'arrowRight' : 'download'} size={14} />
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .files-page {
    height: 100%;
    overflow: auto;
    padding: 24px 28px 40px;
  }
  .crumbs {
    display: flex;
    align-items: center;
    gap: 5px;
    flex-wrap: wrap;
    margin: 0 0 14px;
    font-size: 12.5px;
    color: var(--text-3);
  }
  .crumbs button {
    color: var(--text-2);
    border-radius: 3px;
    padding: 2px 4px;
  }
  .crumbs button:hover {
    color: var(--accent);
    background: var(--surface-3);
  }
  .list {
    overflow: hidden;
  }
  .row {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 10px 14px;
    border-bottom: 1px solid var(--border);
    color: var(--text-2);
    text-align: left;
  }
  .row:last-child {
    border-bottom: none;
  }
  .row:hover {
    background: var(--surface-2);
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--text);
    font-size: 13px;
  }
  .meta {
    color: var(--text-3);
    font-size: 11.5px;
    white-space: nowrap;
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
    padding: 14px 16px;
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
    border-radius: var(--radius);
    font-size: 13px;
  }
  @media (max-width: 760px) {
    .files-page {
      padding: 16px 14px 32px;
    }
  }
</style>

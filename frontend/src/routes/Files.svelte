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
  import IconButton from '$lib/components/IconButton.svelte'
  import Dialog from '$lib/components/Dialog.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import { toast } from '$lib/stores/toast.svelte'
  import { app } from '$lib/stores/app.svelte'

  let { server }: { server: Server } = $props()
  let path = $state('')
  let entries = $state<FileEntry[]>([])
  let loading = $state(true)
  let error = $state('')
  let uploading = $state(false)
  let input: HTMLInputElement | null = $state(null)
  let createOpen = $state(false)
  let createDir = $state(false)
  let createName = $state('')
  let creating = $state(false)
  let deleteEntry = $state<FileEntry | null>(null)
  let deleteOpen = $state(false)
  let deleting = $state(false)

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

  async function upload(files: File[]) {
    if (files.length === 0) return
    uploading = true
    error = ''
    try {
      await api.uploadFiles(server.id, path, files)
      await load(path)
      toast.success(`已上传 ${files.length} 个文件`)
    } catch (err) {
      error = errorMessage(err)
    } finally {
      uploading = false
    }
  }

  async function create() {
    const name = createName.trim()
    if (!name) return
    creating = true
    error = ''
    try {
      await api.createFile(server.id, path, name, createDir)
      createOpen = false
      createName = ''
      await load(path)
    } catch (err) {
      error = errorMessage(err)
    } finally {
      creating = false
    }
  }

  async function remove() {
    if (!deleteEntry) return
    deleting = true
    try {
      await api.deleteFile(server.id, deleteEntry.path)
      deleteEntry = null
      deleteOpen = false
      await load(path)
      toast.success('已删除')
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      deleting = false
    }
  }

  async function openFolder() {
    try {
      await api.openFolder(server.id, path)
    } catch (err) {
      toast.error(errorMessage(err))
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
    {#if app.meta?.auth.local}
      <Button variant="secondary" size="sm" onclick={openFolder}>
        <Icon name="folderOpen" size={14} /> 在文件夹中查看
      </Button>
    {/if}
    <Button variant="secondary" size="sm" onclick={() => { createDir = false; createName = ''; createOpen = true }}>
      <Icon name="plus" size={14} /> 新建文件
    </Button>
    <Button variant="secondary" size="sm" onclick={() => { createDir = true; createName = ''; createOpen = true }}>
      <Icon name="folderOpen" size={14} /> 新建文件夹
    </Button>
    <Button variant="secondary" size="sm" onclick={() => input?.click()} disabled={uploading}>
      <Icon name="upload" size={14} /> 上传
    </Button>
    <Button variant="secondary" size="sm" onclick={() => load(path)} disabled={loading}>刷新</Button>
  </PageHeader>

  <input
    bind:this={input}
    class="file-input"
    type="file"
    multiple
    onchange={(event) => {
      const files = [...(event.currentTarget.files ?? [])]
      event.currentTarget.value = ''
      void upload(files)
    }}
  />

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
        <div
          class="row"
          role="button"
          tabindex="0"
          onclick={() => open(entry)}
          onkeydown={(event) => {
            if (event.key === 'Enter' || event.key === ' ') {
              event.preventDefault()
              open(entry)
            }
          }}
        >
          <Icon name={entry.dir ? 'folderOpen' : 'fileHash'} size={18} />
          <span class="name">{entry.name}</span>
          <span class="meta">{entry.dir ? '目录' : formatSize(entry.size)}</span>
          <IconButton
            name="delete"
            label="删除"
            size={14}
            onclick={(event) => {
              event.stopPropagation()
              deleteEntry = entry
              deleteOpen = true
            }}
          />
        </div>
      {/each}
    </div>
  {/if}
</div>

<Dialog bind:open={createOpen} title={createDir ? '新建文件夹' : '新建文件'} width={420}>
  <TextField label="名称" bind:value={createName} placeholder={createDir ? '文件夹名称' : '文件名'} />
  {#snippet footer()}
    <Button variant="subtle" onclick={() => (createOpen = false)}>取消</Button>
    <Button variant="primary" loading={creating} disabled={!createName.trim()} onclick={create}>创建</Button>
  {/snippet}
</Dialog>

<Dialog bind:open={deleteOpen} title="删除">
  <p class="dialog-text">
    确定删除 <strong>{deleteEntry?.name}</strong>{deleteEntry?.dir ? ' 及其全部内容' : ''}？
  </p>
  {#snippet footer()}
    <Button variant="subtle" onclick={() => { deleteOpen = false; deleteEntry = null }}>取消</Button>
    <Button variant="danger" loading={deleting} onclick={remove}>删除</Button>
  {/snippet}
</Dialog>

<style>
  .files-page {
    height: 100%;
    overflow: auto;
    padding: 24px 28px 40px;
  }
  .file-input {
    display: none;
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
    cursor: pointer;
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
  .dialog-text {
    margin: 0;
    color: var(--text-2);
    font-size: 13px;
    line-height: 1.7;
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

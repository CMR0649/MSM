<script lang="ts">
  import { onMount } from 'svelte'
  import type { ModEntry, Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import { app } from '$lib/stores/app.svelte'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import Spinner from '$lib/components/Spinner.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Dialog from '$lib/components/Dialog.svelte'

  let { server }: { server: Server } = $props()
  let mods = $state<ModEntry[]>([])
  let loading = $state(true)
  let uploading = $state(false)
  let error = $state('')
  let dragActive = $state(false)
  let input: HTMLInputElement | null = $state(null)
  let deleteTarget = $state<ModEntry | null>(null)
  let deleteOpen = $state(false)
  let deleting = $state(false)

  onMount(() => {
    void load()
    const nativeOff = app.onEvent((event) => {
      if (event.type !== 'files-dropped') return
      const data = event.data as { files?: string[]; target?: string }
      if (!data || data.target !== 'mods-drop-target' || !data.files?.length) return
      void importPaths(data.files)
    })
    const over = (event: DragEvent) => {
      if (!event.dataTransfer?.types.includes('Files')) return
      event.preventDefault()
      dragActive = true
    }
    const leave = (event: DragEvent) => {
      if (!event.relatedTarget) dragActive = false
    }
    const drop = (event: DragEvent) => {
      event.preventDefault()
      dragActive = false
      if (event.dataTransfer?.files?.length) void upload([...event.dataTransfer.files])
    }
    window.addEventListener('dragover', over)
    window.addEventListener('dragleave', leave)
    window.addEventListener('drop', drop)
    return () => {
      nativeOff()
      window.removeEventListener('dragover', over)
      window.removeEventListener('dragleave', leave)
      window.removeEventListener('drop', drop)
    }
  })

  async function load() {
    loading = true
    error = ''
    try {
      const res = await api.mods(server.id)
      mods = res.mods ?? []
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  function pick() {
    input?.click()
  }

  async function upload(files: File[]) {
    const jars = files.filter((file) => file.name.toLowerCase().endsWith('.jar'))
    if (jars.length === 0) {
      error = '请选择 .jar 模组文件'
      return
    }
    uploading = true
    error = ''
    try {
      await api.uploadMods(server.id, jars)
      await load()
      toast.success(`已添加 ${jars.length} 个模组`)
    } catch (err) {
      error = errorMessage(err)
    } finally {
      uploading = false
    }
  }

  async function importPaths(files: string[]) {
    uploading = true
    error = ''
    try {
      const res = await api.importMods(server.id, files)
      await load()
      toast.success(`已添加 ${res.imported} 个模组`)
    } catch (err) {
      error = errorMessage(err)
    } finally {
      uploading = false
    }
  }

  async function toggle(mod: ModEntry) {
    try {
      await api.toggleMod(server.id, mod.file)
      await load()
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }

  async function remove() {
    if (!deleteTarget) return
    deleting = true
    try {
      await api.deleteMod(server.id, deleteTarget.file)
      deleteTarget = null
      deleteOpen = false
      await load()
      toast.success('模组已删除')
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      deleting = false
    }
  }
</script>

<div
  class="mods-page"
  id="mods-drop-target"
  data-file-drop-target="mods"
  role="region"
  aria-label="模组列表"
  class:drag-active={dragActive}
>
  <PageHeader title="模组 / 插件">
    <Button variant="primary" size="sm" onclick={pick} disabled={uploading}>
      {#if uploading}<Spinner size={13} />{:else}<Icon name="plus" size={15} />{/if}
      添加模组
    </Button>
  </PageHeader>

  <input
    bind:this={input}
    class="file-input"
    type="file"
    accept=".jar"
    multiple
    onchange={(event) => {
      const files = [...(event.currentTarget.files ?? [])]
      event.currentTarget.value = ''
      void upload(files)
    }}
  />

  {#if dragActive}
    <div class="drop-overlay">
      <div class="drop-card">
        <Icon name="upload" size={26} />
        <span>松开以添加 .jar 模组</span>
      </div>
    </div>
  {/if}

  {#if error}
    <div class="error">{error}</div>
  {/if}

  {#if loading}
    <div class="loading"><Spinner size={18} /> 正在读取模组…</div>
  {:else if mods.length === 0}
    <div class="card"><EmptyState icon="mods" title="还没有模组">
      <Button variant="secondary" size="sm" onclick={pick}>选择 .jar 文件</Button>
    </EmptyState></div>
  {:else}
    <div class="card list">
      {#each mods as mod (mod.file)}
        <div class="row" class:disabled={!mod.enabled}>
          <Icon name="mods" size={18} />
          <div class="names">
            <span class="name">{mod.name}</span>
            <span class="file mono">{mod.file}</span>
          </div>
          <span class="badge" class:off={!mod.enabled}>{mod.enabled ? '已启用' : '已禁用'}</span>
          <Button variant="subtle" size="sm" onclick={() => toggle(mod)}>
            {mod.enabled ? '禁用' : '启用'}
          </Button>
          <IconButton name="delete" label="删除模组" size={15} onclick={() => { deleteTarget = mod; deleteOpen = true }} />
        </div>
      {/each}
    </div>
  {/if}
</div>

<Dialog bind:open={deleteOpen} title="删除模组">
  <p class="dialog-text">确定删除 <strong>{deleteTarget?.name}</strong>？</p>
  {#snippet footer()}
    <Button variant="subtle" onclick={() => { deleteOpen = false; deleteTarget = null }}>取消</Button>
    <Button variant="danger" loading={deleting} onclick={remove}>删除</Button>
  {/snippet}
</Dialog>

<style>
  .mods-page {
    position: relative;
    height: 100%;
    overflow: auto;
    padding: 24px 28px 40px;
  }
  .file-input {
    display: none;
  }
  .list {
    overflow: hidden;
  }
  .row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 11px 14px;
    border-bottom: 1px solid var(--border);
    color: var(--text-2);
  }
  .row:last-child {
    border-bottom: none;
  }
  .row.disabled {
    opacity: 0.62;
  }
  .names {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .name {
    color: var(--text);
    font-size: 13px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .file {
    color: var(--text-3);
    font-size: 11px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .badge {
    padding: 2px 7px;
    color: var(--accent);
    background: color-mix(in srgb, var(--accent) 10%, var(--surface));
    border-radius: 999px;
    font-size: 11px;
    white-space: nowrap;
  }
  .badge.off {
    color: var(--text-3);
    background: var(--surface-3);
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
  :global(.file-drop-target-active) {
    outline: 2px dashed var(--accent);
    outline-offset: -2px;
  }
  .drop-overlay {
    position: absolute;
    inset: 0;
    z-index: 20;
    display: flex;
    align-items: center;
    justify-content: center;
    background: color-mix(in srgb, var(--surface) 80%, transparent);
    border: 2px dashed var(--accent);
    border-radius: var(--radius);
    pointer-events: none;
  }
  .drop-card {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 18px 22px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-2);
    color: var(--text);
    font-size: 14px;
  }
  .dialog-text {
    margin: 0;
    color: var(--text-2);
    font-size: 13px;
    line-height: 1.7;
  }
  @media (max-width: 760px) {
    .mods-page {
      padding: 16px 14px 32px;
    }
    .file {
      display: none;
    }
  }
</style>

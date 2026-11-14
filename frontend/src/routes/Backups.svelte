<script lang="ts">
  import { onMount } from 'svelte'
  import type { BackupInfo, Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import Spinner from '$lib/components/Spinner.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Dialog from '$lib/components/Dialog.svelte'

  let { server }: { server: Server } = $props()
  let backups = $state<BackupInfo[]>([])
  let loading = $state(true)
  let creating = $state(false)
  let error = $state('')
  let restoreTarget = $state<BackupInfo | null>(null)
  let restoreOpen = $state(false)
  let restoring = $state(false)
  let deleteTarget = $state<BackupInfo | null>(null)
  let deleteOpen = $state(false)
  let deleting = $state(false)

  const stopped = $derived(server.status === 'stopped')

  onMount(() => void load())

  async function load() {
    loading = true
    error = ''
    try {
      const res = await api.backups(server.id)
      backups = res.backups ?? []
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  async function create() {
    creating = true
    error = ''
    try {
      await api.createBackup(server.id)
      await load()
      toast.success('备份已创建')
    } catch (err) {
      error = errorMessage(err)
    } finally {
      creating = false
    }
  }

  async function restore() {
    if (!restoreTarget) return
    restoring = true
    try {
      await api.restoreBackup(server.id, restoreTarget.name)
      restoreOpen = false
      restoreTarget = null
      toast.success('存档已恢复')
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      restoring = false
    }
  }

  async function remove() {
    if (!deleteTarget) return
    deleting = true
    try {
      await api.deleteBackup(server.id, deleteTarget.name)
      deleteTarget = null
      deleteOpen = false
      await load()
      toast.success('备份已删除')
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      deleting = false
    }
  }

  function formatSize(bytes: number) {
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`
  }

  function formatTime(seconds: number) {
    return new Date(seconds * 1000).toLocaleString()
  }
</script>

<div class="backups-page">
  <PageHeader title="备份">
    <Button variant="primary" size="sm" onclick={create} disabled={!stopped || creating}>
      {#if creating}<Spinner size={13} />{:else}<Icon name="plus" size={14} />{/if}
      创建备份
    </Button>
  </PageHeader>

  {#if error}
    <div class="error">{error}</div>
  {/if}

  {#if loading}
    <div class="loading"><Spinner size={18} /> 正在读取备份…</div>
  {:else if backups.length === 0}
    <div class="card"><EmptyState icon="backups" title="还没有备份" /></div>
  {:else}
    <div class="card list">
      {#each backups as backup (backup.name)}
        <div class="row">
          <Icon name="backups" size={18} />
          <div class="names">
            <span class="name mono">{backup.name}</span>
            <span class="meta">{formatTime(backup.modTime)} · {formatSize(backup.size)}</span>
          </div>
          <div class="actions">
            <Button
              variant="secondary"
              size="sm"
              disabled={!stopped}
              onclick={() => { restoreTarget = backup; restoreOpen = true }}
            >恢复</Button>
            <Button
              variant="subtle"
              size="sm"
              onclick={() => { deleteTarget = backup; deleteOpen = true }}
            >
              <Icon name="delete" size={14} /> 删除
            </Button>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<Dialog bind:open={deleteOpen} title="删除备份">
  <p class="dialog-text">确定删除 <strong class="mono">{deleteTarget?.name}</strong>？</p>
  {#snippet footer()}
    <Button variant="subtle" onclick={() => { deleteOpen = false; deleteTarget = null }}>取消</Button>
    <Button variant="danger" loading={deleting} onclick={remove}>删除</Button>
  {/snippet}
</Dialog>

<Dialog bind:open={restoreOpen} title="恢复存档">
  <p class="dialog-text">
    将使用 <strong>{restoreTarget?.name}</strong> 替换当前存档。当前存档会重命名为
    <span class="mono">{restoreTarget?.world ?? 'world'}-backup</span>。
  </p>
  {#snippet footer()}
    <Button variant="subtle" onclick={() => { restoreOpen = false; restoreTarget = null }}>取消</Button>
    <Button variant="primary" loading={restoring} onclick={restore}>恢复</Button>
  {/snippet}
</Dialog>

<style>
  .backups-page {
    height: 100%;
    overflow: auto;
    padding: 24px 28px 40px;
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
  .actions {
    display: flex;
    align-items: center;
    gap: 4px;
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
  .meta {
    color: var(--text-3);
    font-size: 11.5px;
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
  .dialog-text {
    margin: 0;
    color: var(--text-2);
    font-size: 13px;
    line-height: 1.7;
  }
  @media (max-width: 760px) {
    .backups-page {
      padding: 16px 14px 32px;
    }
  }
</style>

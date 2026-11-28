<script lang="ts">
  import { onMount } from 'svelte'
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import Button from '$lib/components/Button.svelte'
  import Dialog from '$lib/components/Dialog.svelte'
  import JavaDownloadDialog from '$lib/features/JavaDownloadDialog.svelte'
  import { api } from '$lib/api/client'
  import { app } from '$lib/stores/app.svelte'
  import { toast } from '$lib/stores/toast.svelte'
  import { errorMessage } from '$lib/format'
  import type { JavaProgress, JavaRuntime } from '$lib/api/types'

  let runtimes = $state<JavaRuntime[]>([])
  let loading = $state(false)
  let error = $state('')
  let downloadOpen = $state(false)
  let deleteOpen = $state(false)
  let deleteTarget = $state<JavaRuntime | null>(null)
  let adding = $state(false)

  onMount(() => {
    void load()
    return app.onEvent((event) => {
      if (event.type !== 'java') return
      const progress = event.data as JavaProgress
      if (progress?.phase === 'done') void load()
    })
  })

  $effect(() => {
    if (!deleteOpen) deleteTarget = null
  })

  async function load(scan = false) {
    loading = true
    error = ''
    try {
      const res = scan ? await api.scanJava() : await api.javaRuntimes()
      runtimes = res.runtimes
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  async function addManual() {
    adding = true
    try {
      const res = await api.pickJava()
      if (!res.canceled) {
        await load()
        toast.success('Java 已添加')
      }
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      adding = false
    }
  }

  async function toggle(rt: JavaRuntime) {
    try {
      await api.disableJava(rt.id, !rt.disabled)
      rt.disabled = !rt.disabled
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }

  async function remove() {
    if (!deleteTarget) return
    try {
      await api.deleteJava(deleteTarget.id)
      deleteOpen = false
      toast.success('Java 已删除')
      await load()
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
</script>

<section class="card java-section">
  <div class="section-head">
    <h2>Java 管理</h2>
    <div class="head-actions">
      {#if app.meta?.shell === 'desktop'}
        <IconButton name="plus" label="手动添加 Java" onclick={addManual} disabled={adding} />
      {/if}
      <IconButton name="download" label="下载 Java" onclick={() => (downloadOpen = true)} />
      <IconButton name="refresh" label="重新扫描" onclick={() => load(true)} />
    </div>
  </div>

  {#if error}
    <div class="error"><Icon name="warning" size={14} /> {error}</div>
  {/if}

  <div class="java-list">
    {#each runtimes as rt (rt.id)}
      <div class="java-row" class:disabled={rt.disabled}>
        <div class="java-main">
          <div class="java-line">
            <span class="java-name">{rt.kind} {rt.version}</span>
            <span class="tag">Java {rt.major}{rt.lts ? ' (LTS)' : ''}</span>
            <span class="vendor">{rt.vendor}</span>
            <span class="source">{rt.managed ? '托管' : rt.source === 'manual' ? '手动' : '系统'}</span>
          </div>
          <div class="java-path mono" title={rt.path}>{rt.path}</div>
        </div>
        <div class="java-actions">
          <button
            type="button"
            class="switch"
            class:on={!rt.disabled}
            aria-pressed={!rt.disabled}
            title={rt.disabled ? '启用' : '禁用'}
            aria-label={rt.disabled ? '启用' : '禁用'}
            onclick={() => toggle(rt)}
          >
            <span class="thumb"></span>
          </button>
          {#if rt.managed || rt.source === 'manual'}
            <IconButton
              name="delete"
              label="删除"
              size={16}
              onclick={() => {
                deleteTarget = rt
                deleteOpen = true
              }}
            />
          {/if}
        </div>
      </div>
    {:else}
      <div class="empty">{loading ? '正在读取 Java…' : '未找到 Java'}</div>
    {/each}
  </div>
</section>

<JavaDownloadDialog bind:open={downloadOpen} oninstalled={() => load()} />

<Dialog bind:open={deleteOpen} title="删除 Java">
  {#if deleteTarget}
    <p class="dialog-text">将删除 <span class="mono">{deleteTarget.path}</span>。</p>
  {/if}
  {#snippet footer()}
    <Button variant="subtle" onclick={() => (deleteOpen = false)}>取消</Button>
    <Button variant="danger" onclick={remove}>删除</Button>
  {/snippet}
</Dialog>

<style>
  .java-section {
    padding: 18px 20px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  .section-head h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 500;
  }
  .head-actions {
    display: flex;
    gap: 2px;
  }
  .java-list {
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }
  .java-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 12px 14px;
    background: var(--surface);
    border-bottom: 1px solid var(--border);
  }
  .java-row:last-child {
    border-bottom: none;
  }
  .java-row.disabled {
    opacity: 0.55;
  }
  .java-main {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .java-line {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    min-width: 0;
  }
  .java-name {
    font-size: 14px;
  }
  .tag {
    padding: 1px 6px;
    border-radius: 4px;
    background: var(--accent-subtle);
    color: var(--accent);
    font-size: 11px;
    white-space: nowrap;
  }
  .vendor {
    color: var(--text-2);
    font-size: 12px;
  }
  .source {
    color: var(--text-3);
    font-size: 11px;
  }
  .java-path {
    font-size: 12px;
    color: var(--text-3);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mono {
    font-family: var(--font-mono);
  }
  .java-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    flex: none;
  }
  .switch {
    position: relative;
    width: 36px;
    height: 20px;
    border-radius: 999px;
    background: var(--border-strong);
    transition: background-color var(--motion-fast) var(--ease-enter);
  }
  .switch.on {
    background: var(--accent);
  }
  .thumb {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.25);
    transition: transform var(--motion-fast) var(--ease-enter);
  }
  .switch.on .thumb {
    transform: translateX(16px);
  }
  .empty {
    padding: 24px;
    text-align: center;
    color: var(--text-3);
    font-size: 13px;
  }
  .error {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--danger);
  }
  .dialog-text {
    margin: 0;
    font-size: 13px;
    color: var(--text-2);
    word-break: break-all;
  }
</style>

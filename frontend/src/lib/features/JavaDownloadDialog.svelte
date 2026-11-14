<script lang="ts">
  import { onMount } from 'svelte'
  import Dialog from '$lib/components/Dialog.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import { api } from '$lib/api/client'
  import { app } from '$lib/stores/app.svelte'
  import { toast } from '$lib/stores/toast.svelte'
  import { errorMessage } from '$lib/format'
  import type { JavaProgress, JavaRuntime } from '$lib/api/types'

  let {
    open = $bindable(false),
    initialMajor = 0,
    oninstalled,
  }: {
    open?: boolean
    initialMajor?: number
    oninstalled?: (major: number) => void
  } = $props()

  const majors = [8, 16, 17, 21, 25]
  const phaseLabel: Record<string, string> = {
    resolving: '解析版本',
    downloading: '下载中',
    extracting: '解压中',
    installing: '安装中',
    done: '完成',
    error: '失败',
  }

  let runtimes = $state<JavaRuntime[]>([])
  let loading = $state(false)
  let error = $state('')
  let job = $state<(JavaProgress & { canceling?: boolean }) | null>(null)

  const installed = $derived.by(() => {
    const map = new Map<number, JavaRuntime>()
    for (const rt of runtimes) if (rt.managed) map.set(rt.major, rt)
    return map
  })

  onMount(() => {
    const off = app.onEvent((event) => {
      if (event.type !== 'java') return
      const progress = event.data as JavaProgress
      if (!progress || progress.jobId !== job?.jobId) return
      job = { ...progress, canceling: job?.canceling }
      if (progress.phase === 'done') {
        job = null
        void load()
        toast.success(`Java ${progress.major} 下载完成`)
        oninstalled?.(progress.major)
      } else if (progress.phase === 'error') {
        error = progress.error ?? '下载失败'
        job = null
      }
    })
    return off
  })

  $effect(() => {
    if (!open) return
    void load()
    error = ''
  })

  async function load() {
    loading = true
    try {
      const res = await api.javaRuntimes()
      runtimes = res.runtimes
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  async function start(major: number) {
    error = ''
    try {
      const target = installed.get(major)
      const { jobId } = await api.downloadJava(major, !!target)
      job = { jobId, major, phase: 'resolving', downloaded: 0, total: 0 }
    } catch (err) {
      error = errorMessage(err)
    }
  }

  async function cancel() {
    if (!job) return
    job = { ...job, canceling: true }
    try {
      await api.cancelJavaJob(job.jobId)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }

  function percent(progress: JavaProgress) {
    if (!progress.total) return 0
    return Math.max(0, Math.min(100, Math.round((progress.downloaded / progress.total) * 100)))
  }

  function size(bytes: number) {
    if (!bytes) return ''
    const mb = bytes / 1024 / 1024
    return mb >= 1024 ? (mb / 1024).toFixed(1) + ' GB' : mb.toFixed(0) + ' MB'
  }
</script>

<Dialog bind:open title="下载 Java" width={560}>
  <div class="downloads">
    {#each majors as major (major)}
      {@const rt = installed.get(major)}
      {@const active = job?.major === major}
      <div class="download-row">
        <div class="download-main">
          <div class="line">
            <span class="name">Java {major}</span>
            {#if major === 8 || major === 17 || major === 21 || major === 25}
              <span class="tag">LTS</span>
            {/if}
            <span class="vendor">Zulu JDK</span>
          </div>
          <div class="detail">
            {#if rt}
              <span class="mono">{rt.version}</span>
              <span class="muted">已安装</span>
            {:else}
              <span class="muted">未安装</span>
            {/if}
          </div>
          {#if active && job}
            <div class="progress-line">
              <div class="progress-track">
                <div class="progress-fill" style:width="{percent(job)}%"></div>
              </div>
              <span class="progress-text">
                {phaseLabel[job.phase] ?? job.phase}
                {#if job.phase === 'downloading' && job.total}
                  · {size(job.downloaded)} / {size(job.total)}
                {/if}
              </span>
            </div>
          {/if}
        </div>
        {#if active && job}
          <Button variant="subtle" size="sm" disabled={job.canceling} onclick={cancel}>
            {job.canceling ? '取消中' : '取消'}
          </Button>
        {:else}
          <Button
            variant="secondary"
            size="sm"
            disabled={!!job && !active}
            onclick={() => start(major)}
          >
            {rt ? '重新下载' : '下载'}
          </Button>
        {/if}
      </div>
    {/each}
  </div>
  {#if loading}<div class="muted">读取中…</div>{/if}
  {#if error}<div class="error"><Icon name="warning" size={14} /> {error}</div>{/if}
  {#snippet footer()}
    <Button variant="secondary" onclick={() => (open = false)}>关闭</Button>
  {/snippet}
</Dialog>

<style>
  .downloads {
    display: flex;
    flex-direction: column;
  }
  .download-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 12px 0;
    border-bottom: 1px solid var(--border);
  }
  .download-row:last-child {
    border-bottom: none;
  }
  .download-main {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .line {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .name {
    font-size: 14px;
  }
  .tag {
    padding: 1px 6px;
    border-radius: 4px;
    background: var(--accent-subtle);
    color: var(--accent);
    font-size: 11px;
  }
  .vendor,
  .muted {
    color: var(--text-3);
    font-size: 12px;
  }
  .detail {
    display: flex;
    gap: 8px;
    font-size: 12px;
    color: var(--text-2);
  }
  .mono {
    font-family: var(--font-mono);
  }
  .progress-line {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 4px;
    width: 300px;
    max-width: 100%;
  }
  .progress-track {
    flex: 1;
    height: 4px;
    background: var(--surface-3);
    border-radius: 2px;
    overflow: hidden;
  }
  .progress-fill {
    height: 100%;
    background: var(--accent);
    transition: width 0.2s linear;
  }
  .progress-text {
    font-size: 11px;
    color: var(--text-3);
    white-space: nowrap;
  }
  .error {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 10px;
    font-size: 12px;
    color: var(--danger);
  }
</style>

<script lang="ts">
  import { onMount } from 'svelte'
  import type { Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { errorMessage } from '$lib/format'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'

  let { server }: { server: Server } = $props()
  let lines = $state<string[]>([])
  let query = $state('')
  let loading = $state(true)
  let error = $state('')
  let content: HTMLPreElement | null = $state(null)
  let stick = true

  const filtered = $derived(
    query.trim()
      ? lines.filter((line) => line.toLowerCase().includes(query.trim().toLowerCase()))
      : lines,
  )

  $effect(() => {
    // Keep the newest log line visible unless the user has scrolled up.
    void filtered
    if (stick && content) {
      requestAnimationFrame(() => {
        if (content) content.scrollTop = content.scrollHeight
      })
    }
  })

  function onScroll() {
    if (!content) return
    stick = content.scrollHeight - content.scrollTop - content.clientHeight < 40
  }

  onMount(() => {
    void load()
    const timer = window.setInterval(() => void load(true), 3000)
    return () => window.clearInterval(timer)
  })

  async function load(silent = false) {
    if (!silent) loading = true
    error = ''
    try {
      const res = await api.logs(server.id, 2000)
      lines = res.lines ?? []
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }
</script>

<div class="logs">
  <PageHeader title="日志" description="logs/latest.log">
    <div class="search">
      <Icon name="search" size={15} />
      <input bind:value={query} aria-label="过滤日志" placeholder="过滤日志" />
    </div>
    <Button variant="secondary" size="sm" onclick={() => load()} disabled={loading}>刷新</Button>
  </PageHeader>

  {#if error}
    <div class="error">{error}</div>
  {:else if loading && lines.length === 0}
    <div class="card empty">正在读取 logs/latest.log…</div>
  {:else if filtered.length === 0}
    <div class="card">
      <EmptyState icon="logs" title={query ? '没有匹配的日志' : '暂无日志'} />
    </div>
  {:else}
    <pre bind:this={content} class="card log-content" onscroll={onScroll}>{filtered.join('\n')}</pre>
  {/if}
</div>

<style>
  .logs {
    padding: 24px 28px 40px;
    max-width: 1200px;
    margin: 0 auto;
  }
  .search {
    display: flex;
    align-items: center;
    gap: 7px;
    height: 34px;
    padding: 0 10px;
    color: var(--text-3);
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius);
  }
  .search:focus-within {
    border-color: var(--accent);
  }
  .search input {
    width: 160px;
    border: none;
    outline: none;
    background: transparent;
    color: var(--text);
    font-size: 13px;
  }
  .log-content {
    margin: 0;
    max-height: calc(100vh - 190px);
    overflow: auto;
    padding: 12px 14px;
    font-family: var(--font-mono);
    font-size: 12px;
    line-height: 1.6;
    white-space: pre;
    color: var(--text-2);
  }
  .empty {
    padding: 28px;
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
    .logs {
      padding: 16px 14px 32px;
    }
    .search input {
      width: 120px;
    }
  }
</style>

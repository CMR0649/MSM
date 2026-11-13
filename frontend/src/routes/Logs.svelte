<script lang="ts">
  import { onMount } from 'svelte'
  import type { ConsoleLine, Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { app } from '$lib/stores/app.svelte'
  import { formatClock } from '$lib/format'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import Select from '$lib/components/Select.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'

  let { server }: { server: Server } = $props()
  let lines = $state<ConsoleLine[]>([])
  let query = $state('')
  let level = $state('all')

  const filtered = $derived(
    lines.filter((line) => {
      if (level !== 'all' && line.level.toLowerCase() !== level) return false
      const q = query.trim().toLowerCase()
      return !q || line.text.toLowerCase().includes(q)
    }),
  )

  onMount(() => {
    void api.console(server.id, 200).then((res) => (lines = res.lines))
    const off = app.onEvent((event) => {
      if (event.serverId !== server.id || event.type !== 'console') return
      const line = event.data as ConsoleLine
      if (line) lines = [...lines, line].slice(-500)
    })
    return off
  })
</script>

<div class="logs">
  <PageHeader title="日志" description="按级别与关键字过滤服务器输出">
    <div class="filters">
      <div class="search">
        <Icon name="search" size={15} />
        <input bind:value={query} placeholder="过滤日志" aria-label="过滤日志" />
      </div>
      <Select
        bind:value={level}
        options={[
          { value: 'all', label: '全部级别' },
          { value: 'info', label: 'INFO' },
          { value: 'warn', label: 'WARN' },
          { value: 'error', label: 'ERROR' },
        ]}
      />
    </div>
  </PageHeader>

  {#if filtered.length === 0}
    <div class="card">
      <EmptyState icon="logs" title="没有匹配的日志" description="调整过滤条件，或等待服务器产生新的输出。" />
    </div>
  {:else}
    <div class="card log-list">
      {#each filtered as line (line.t + line.text)}
        <div class="row {line.level.toLowerCase()}">
          <span class="time mono">{formatClock(line.t)}</span>
          <span class="level">{line.level}</span>
          <span class="text">{line.text}</span>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .logs {
    padding: 24px 28px 40px;
    max-width: 1200px;
    margin: 0 auto;
  }
  .filters {
    display: flex;
    align-items: flex-end;
    gap: 8px;
    flex-wrap: wrap;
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
  .log-list {
    overflow: hidden;
  }
  .row {
    display: grid;
    grid-template-columns: 74px 54px 1fr;
    gap: 10px;
    padding: 6px 14px;
    border-bottom: 1px solid var(--border);
    font-family: var(--font-mono);
    font-size: 12px;
    line-height: 1.6;
  }
  .row:last-child {
    border-bottom: none;
  }
  .time {
    color: var(--text-3);
  }
  .level {
    color: var(--text-3);
  }
  .row.warn .level,
  .row.warn .text {
    color: var(--warning);
  }
  .row.error .level,
  .row.error .text {
    color: var(--danger);
  }
  .text {
    white-space: pre-wrap;
    word-break: break-word;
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

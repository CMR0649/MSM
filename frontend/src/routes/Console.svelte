<script lang="ts">
  import { onMount } from 'svelte'
  import type { ConsoleLine, Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { app } from '$lib/stores/app.svelte'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import { toast } from '$lib/stores/toast.svelte'
  import { errorMessage } from '$lib/format'
  import Button from '$lib/components/Button.svelte'
  import ConsoleView from '$lib/features/ConsoleView.svelte'

  let { server }: { server: Server } = $props()
  let lines = $state<ConsoleLine[]>([])
  let loading = $state(true)

  onMount(() => {
    void load()
    const off = app.onEvent((event) => {
      if (event.serverId !== server.id || event.type !== 'console') return
      const line = event.data as ConsoleLine
      if (line) lines = [...lines, line].slice(-500)
    })
    return off
  })

  async function send(command: string) {
    try {
      await api.command(server.id, command)
    } catch (error) {
      toast.error(errorMessage(error))
    }
  }

  async function load() {
    loading = true
    try {
      const res = await api.console(server.id, 200)
      lines = res.lines ?? []
    } finally {
      loading = false
    }
  }
</script>

<div class="console-page">
  <PageHeader title="控制台">
    <Button size="sm" variant="secondary" onclick={load} disabled={loading}>刷新</Button>
  </PageHeader>
  <div class="console-wrap">
    {#if loading}
      <div class="console-loading">正在读取日志…</div>
    {:else}
      <ConsoleView {lines} interactive onsend={send} height="100%" />
    {/if}
  </div>
</div>

<style>
  .console-page {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    padding: 24px 28px 24px;
  }
  .console-wrap {
    flex: 1;
    min-height: 200px;
  }
  .console-loading {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    min-height: 200px;
    color: var(--text-3);
    font-size: 13px;
    background: #141414;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
  }
  @media (max-width: 760px) {
    .console-page {
      padding: 16px 14px;
    }
  }
</style>

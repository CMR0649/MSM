<script lang="ts">
  import type { ConsoleLine } from '$lib/api/types'
  import { formatClock } from '$lib/format'

  let {
    lines,
    interactive = false,
    onsend,
    height = '100%',
  }: {
    lines: ConsoleLine[]
    interactive?: boolean
    onsend?: (command: string) => void
    height?: string
  } = $props()

  let box = $state<HTMLDivElement | null>(null)
  let command = $state('')

  $effect(() => {
    lines.length
    if (!box) return
    const nearBottom = box.scrollHeight - box.scrollTop - box.clientHeight < 80
    if (nearBottom) {
      queueMicrotask(() => box?.scrollTo({ top: box.scrollHeight }))
    }
  })

  function submit(event: SubmitEvent) {
    event.preventDefault()
    const value = command.trim()
    if (!value || !onsend) return
    onsend(value)
    command = ''
  }
</script>

<div class="console" style:height>
  <div class="scroll" bind:this={box}>
    {#if lines.length === 0}
      <div class="empty">暂无日志</div>
    {/if}
    {#each lines as line, index (index)}
      <div class="line {line.level.toLowerCase()}">
        <span class="time">{formatClock(line.t)}</span>
        <span class="text">{line.text}</span>
      </div>
    {/each}
  </div>
  {#if interactive}
    <form class="input" onsubmit={submit}>
      <span class="prompt">&gt;</span>
      <input bind:value={command} disabled={!onsend} aria-label="服务器命令" />
    </form>
  {/if}
</div>

<style>
  .console {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    background: #141414;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    color: #d6d6d6;
  }
  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 12px 14px;
    font-family: var(--font-mono);
    font-size: 12.5px;
    line-height: 1.65;
  }
  .empty {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    min-height: 120px;
    color: #888;
    font-family: var(--font-sans);
    font-size: 13px;
  }
  .line {
    display: flex;
    gap: 10px;
    white-space: pre-wrap;
    word-break: break-word;
  }
  .time {
    flex: none;
    color: #777;
    user-select: none;
  }
  .text {
    min-width: 0;
  }
  .line.warn .text {
    color: #f5c451;
  }
  .line.error .text {
    color: #ff7b72;
  }
  .input {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 14px;
    border-top: 1px solid #2c2c2c;
    background: #1b1b1b;
  }
  .prompt {
    color: var(--accent);
    font-family: var(--font-mono);
  }
  .input input {
    flex: 1;
    min-width: 0;
    border: none;
    outline: none;
    background: transparent;
    color: #e8e8e8;
    font-family: var(--font-mono);
    font-size: 12.5px;
  }
  .input input::placeholder {
    color: #777;
  }
</style>

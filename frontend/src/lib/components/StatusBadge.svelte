<script lang="ts">
  import type { ServerStatus } from '$lib/api/types'

  let { status, compact = false }: { status: ServerStatus; compact?: boolean } = $props()

  const labels: Record<ServerStatus, string> = {
    running: '运行中',
    stopped: '已停止',
    starting: '启动中',
    stopping: '停止中',
    error: '错误',
  }
  const label = $derived(labels[status] ?? status)
</script>

<span class="badge {status}" class:compact>
  <span class="dot"></span>
  {#if !compact}{label}{/if}
</span>

<style>
  .badge {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 24px;
    padding: 0 9px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 500;
    white-space: nowrap;
    background: var(--surface-3);
    color: var(--text-2);
  }
  .compact {
    width: 18px;
    height: 18px;
    padding: 0;
    justify-content: center;
  }
  .dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: currentColor;
  }
  .running {
    background: color-mix(in srgb, var(--success) 12%, var(--surface));
    color: var(--success);
  }
  .starting,
  .stopping {
    background: color-mix(in srgb, var(--warning) 14%, var(--surface));
    color: color-mix(in srgb, var(--warning) 75%, var(--text));
  }
  .starting .dot,
  .stopping .dot {
    animation: pulse 1.2s ease-in-out infinite;
  }
  .error {
    background: color-mix(in srgb, var(--danger) 12%, var(--surface));
    color: var(--danger);
  }
  @keyframes pulse {
    50% {
      opacity: 0.25;
    }
  }
</style>

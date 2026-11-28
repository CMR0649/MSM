<script lang="ts">
  import { fly } from 'svelte/transition'
  import Icon from './Icon.svelte'
  import { toast } from '$lib/stores/toast.svelte'
  import type { ToastKind } from '$lib/stores/toast.svelte'

  let host = $state<HTMLDivElement | null>(null)

  $effect(() => {
    const count = toast.items.length
    if (!host) return
    let isOpen = false
    try {
      isOpen = host.matches(':popover-open')
    } catch {
      /* popover unsupported */
    }
    if (count === 0) {
      if (isOpen) host.hidePopover()
      return
    }
    // Re-opening raises the popover to the top layer above any open dialog.
    if (isOpen) host.hidePopover()
    try {
      host.showPopover()
    } catch {
      /* popover unsupported */
    }
  })

  const icons: Record<ToastKind, 'info' | 'check' | 'warning' | 'error'> = {
    info: 'info',
    success: 'check',
    warning: 'warning',
    error: 'error',
  }
</script>

<div bind:this={host} class="host" popover="manual" aria-live="polite" aria-atomic="false">
  {#each toast.items as item (item.id)}
    <div class="toast {item.kind}" transition:fly={{ y: 12, duration: 160 }}>
      <span class="icon"><Icon name={icons[item.kind]} size={16} /></span>
      <span class="message">{item.message}</span>
      <button class="close" aria-label="关闭通知" onclick={() => toast.dismiss(item.id)}>
        <Icon name="close" size={14} />
      </button>
    </div>
  {/each}
</div>

<style>
  .host {
    position: fixed;
    inset: auto 16px 16px auto;
    margin: 0;
    padding: 0;
    border: 0;
    background: transparent;
    overflow: visible;
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-width: min(360px, calc(100vw - 32px));
    pointer-events: none;
  }
  .host:not(:popover-open) {
    display: none;
  }
  .toast {
    display: flex;
    align-items: flex-start;
    gap: 9px;
    padding: 10px 10px 10px 12px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-left: 3px solid var(--text-3);
    border-radius: var(--radius);
    box-shadow: var(--shadow-2);
    font-size: 13px;
    pointer-events: auto;
  }
  .icon {
    display: inline-flex;
    margin-top: 1px;
    color: var(--text-2);
  }
  .message {
    flex: 1;
    line-height: 1.45;
    word-break: break-word;
  }
  .close {
    display: inline-flex;
    padding: 2px;
    color: var(--text-3);
    border-radius: 3px;
  }
  .close:hover {
    background: var(--surface-3);
    color: var(--text);
  }
  .success {
    border-left-color: var(--success);
  }
  .success .icon {
    color: var(--success);
  }
  .error {
    border-left-color: var(--danger);
  }
  .error .icon {
    color: var(--danger);
  }
  .warning {
    border-left-color: var(--warning);
  }
  .warning .icon {
    color: var(--warning);
  }
  .info {
    border-left-color: var(--info);
  }
  .info .icon {
    color: var(--info);
  }
</style>

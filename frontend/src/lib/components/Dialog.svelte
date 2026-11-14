<script lang="ts">
  import type { Snippet } from 'svelte'
  import IconButton from './IconButton.svelte'

  let {
    open = $bindable(false),
    title,
    description,
    width = 440,
    closeOnBackdrop = true,
    onbeforeclose,
    children,
    footer,
  }: {
    open?: boolean
    title: string
    description?: string
    width?: number
    closeOnBackdrop?: boolean
    onbeforeclose?: () => boolean | void
    children: Snippet
    footer?: Snippet
  } = $props()

  let dialog: HTMLDialogElement | null = $state(null)

  $effect(() => {
    if (!dialog) return
    if (open && !dialog.open) dialog.showModal()
    else if (!open && dialog.open) dialog.close()
  })

  function requestClose() {
    if (onbeforeclose && onbeforeclose() === false) return
    open = false
  }
</script>

<dialog
  bind:this={dialog}
  onclose={() => (open = false)}
  oncancel={(event) => {
    event.preventDefault()
    requestClose()
  }}
  onclick={(event) => {
    if (event.target === dialog && closeOnBackdrop) requestClose()
  }}
>
  <div class="panel" style:width="{width}px">
    <header class="head">
      <div class="titles">
        <h2>{title}</h2>
        {#if description}<p>{description}</p>{/if}
      </div>
      <IconButton name="close" label="关闭" onclick={requestClose} />
    </header>
    <div class="body">{@render children()}</div>
    {#if footer}<footer class="foot">{@render footer()}</footer>{/if}
  </div>
</dialog>

<style>
  dialog {
    margin: auto;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--text);
    max-width: calc(100vw - 32px);
    max-height: calc(100vh - 32px);
  }
  dialog::backdrop {
    background: var(--overlay);
    backdrop-filter: blur(2px);
  }
  .panel {
    max-width: 100%;
    max-height: calc(100vh - 32px);
    display: flex;
    flex-direction: column;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-2);
    animation: dialog-in var(--motion-normal) var(--ease-enter);
  }
  .head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    padding: 18px 18px 12px;
  }
  .titles h2 {
    margin: 0;
    font-size: 18px;
    font-weight: 500;
  }
  .titles p {
    margin: 4px 0 0;
    font-size: 13px;
    color: var(--text-2);
  }
  .body {
    padding: 4px 18px 18px;
    overflow: auto;
  }
  .foot {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding: 12px 18px;
    border-top: 1px solid var(--border);
    background: var(--surface-2);
    border-radius: 0 0 var(--radius-lg) var(--radius-lg);
  }
  @keyframes dialog-in {
    from {
      opacity: 0;
      transform: scale(0.98) translateY(4px);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }
</style>

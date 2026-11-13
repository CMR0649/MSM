<script lang="ts">
  import type { Snippet } from 'svelte'
  import { fade, fly } from 'svelte/transition'
  import IconButton from './IconButton.svelte'

  let {
    open = $bindable(false),
    title,
    description,
    width = 460,
    children,
    footer,
  }: {
    open?: boolean
    title: string
    description?: string
    width?: number
    children: Snippet
    footer?: Snippet
  } = $props()

  function close() {
    open = false
  }
</script>

<svelte:window
  onkeydown={(event) => {
    if (event.key === 'Escape' && open) close()
  }}
/>

{#if open}
  <div
    class="overlay"
    role="presentation"
    onclick={close}
    transition:fade={{ duration: 140 }}
  ></div>
  <aside
    class="drawer"
    style:width="{width}px"
    aria-label={title}
    transition:fly={{ x: width, duration: 180, opacity: 0.4 }}
  >
    <header class="head">
      <div>
        <h2>{title}</h2>
        {#if description}<p>{description}</p>{/if}
      </div>
      <IconButton name="close" label="关闭" onclick={close} />
    </header>
    <div class="body">{@render children()}</div>
    {#if footer}<footer class="foot">{@render footer()}</footer>{/if}
  </aside>
{/if}

<style>
  .overlay {
    position: fixed;
    inset: 0;
    background: var(--overlay);
    z-index: 40;
  }
  .drawer {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    max-width: 100vw;
    display: flex;
    flex-direction: column;
    background: var(--surface);
    border-left: 1px solid var(--border);
    box-shadow: var(--shadow-2);
    z-index: 41;
  }
  .head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    padding: 18px 18px 12px;
    border-bottom: 1px solid var(--border);
  }
  h2 {
    margin: 0;
    font-size: 18px;
    font-weight: 500;
  }
  p {
    margin: 4px 0 0;
    font-size: 13px;
    color: var(--text-2);
  }
  .body {
    flex: 1;
    overflow: auto;
    padding: 18px;
  }
  .foot {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding: 12px 18px;
    border-top: 1px solid var(--border);
    background: var(--surface-2);
  }
</style>

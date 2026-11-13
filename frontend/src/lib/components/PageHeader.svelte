<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    title,
    description,
    children,
  }: { title: string; description?: string; children?: Snippet } = $props()
</script>

<header class="page-head">
  <div class="titles">
    <h1>{title}</h1>
    {#if description}<p>{description}</p>{/if}
  </div>
  {#if children}
    <div class="actions">{@render children()}</div>
  {/if}
</header>

<style>
  .page-head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
    margin-bottom: 18px;
  }
  h1 {
    margin: 0;
    font-size: 22px;
    font-weight: 500;
    letter-spacing: -0.01em;
  }
  p {
    margin: 4px 0 0;
    font-size: 13px;
    color: var(--text-2);
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
</style>

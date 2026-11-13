<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'
  import type { IconName } from '$lib/icons'

  let {
    icon = 'info',
    title,
    description,
    children,
  }: {
    icon?: IconName
    title: string
    description?: string
    children?: Snippet
  } = $props()
</script>

<div class="empty">
  <div class="art"><Icon name={icon} size={36} strokeWidth={3} /></div>
  <h3>{title}</h3>
  {#if description}<p>{description}</p>{/if}
  {#if children}<div class="action">{@render children()}</div>{/if}
</div>

<style>
  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 56px 24px;
    color: var(--text-2);
  }
  .art {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 64px;
    height: 64px;
    margin-bottom: 14px;
    border-radius: 50%;
    background: var(--surface-3);
    color: var(--text-3);
  }
  h3 {
    margin: 0;
    font-size: 16px;
    font-weight: 500;
    color: var(--text);
  }
  p {
    max-width: 420px;
    margin: 6px 0 0;
    font-size: 13px;
    line-height: 1.6;
  }
  .action {
    margin-top: 18px;
  }
</style>

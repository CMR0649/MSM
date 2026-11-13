<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    children,
    padded = true,
    class: className = '',
  }: { children: Snippet; padded?: boolean; class?: string } = $props()
</script>

<div class="card {className}" class:padded>
  {@render children()}
</div>

<style>
  .card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-1);
  }
  .padded {
    padding: 16px;
  }
</style>

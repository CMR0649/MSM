<script lang="ts">
  import type { Snippet } from 'svelte'
  import Spinner from './Spinner.svelte'

  type Variant = 'primary' | 'secondary' | 'subtle' | 'danger'
  type Size = 'sm' | 'md' | 'lg'

  let {
    variant = 'secondary',
    size = 'md',
    type = 'button',
    disabled = false,
    loading = false,
    full = false,
    title,
    children,
    onclick,
  }: {
    variant?: Variant
    size?: Size
    type?: 'button' | 'submit'
    disabled?: boolean
    loading?: boolean
    full?: boolean
    title?: string
    children: Snippet
    onclick?: (event: MouseEvent) => void
  } = $props()
</script>

<button
  class="btn {variant} {size}"
  class:full
  {type}
  {title}
  disabled={disabled || loading}
  aria-busy={loading}
  {onclick}
>
  {#if loading}<Spinner size={size === 'sm' ? 12 : 14} />{/if}
  {@render children()}
</button>

<style>
  .btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    border: 1px solid transparent;
    border-radius: var(--radius);
    font-weight: 500;
    line-height: 1;
    white-space: nowrap;
    user-select: none;
    transition:
      background-color var(--motion-fast) var(--ease-enter),
      border-color var(--motion-fast) var(--ease-enter),
      color var(--motion-fast) var(--ease-enter),
      transform 60ms linear;
  }
  .btn:active:not(:disabled) {
    transform: translateY(1px);
  }
  .btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  .sm {
    height: 28px;
    padding: 0 10px;
    font-size: 13px;
  }
  .md {
    height: 34px;
    padding: 0 14px;
    font-size: 14px;
  }
  .lg {
    height: 40px;
    padding: 0 18px;
    font-size: 14px;
  }
  .full {
    width: 100%;
  }
  .primary {
    background: var(--accent);
    color: var(--accent-fg);
  }
  .primary:hover:not(:disabled) {
    background: var(--accent-hover);
  }
  .secondary {
    background: var(--surface);
    border-color: var(--border-strong);
    color: var(--text);
  }
  .secondary:hover:not(:disabled) {
    background: var(--surface-2);
    border-color: var(--text-3);
  }
  .subtle {
    background: transparent;
    color: var(--text);
  }
  .subtle:hover:not(:disabled) {
    background: var(--surface-3);
  }
  .danger {
    background: var(--danger);
    color: #fff;
  }
  .danger:hover:not(:disabled) {
    filter: brightness(0.92);
  }
</style>

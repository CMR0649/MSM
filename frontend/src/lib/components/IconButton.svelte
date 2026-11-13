<script lang="ts">
  import Icon from './Icon.svelte'
  import type { IconName } from '$lib/icons'

  let {
    name,
    label,
    size = 18,
    active = false,
    disabled = false,
    onclick,
  }: {
    name: IconName
    label: string
    size?: number
    active?: boolean
    disabled?: boolean
    onclick?: (event: MouseEvent) => void
  } = $props()
</script>

<button
  class="icon-button"
  class:active
  type="button"
  aria-label={label}
  title={label}
  {disabled}
  {onclick}
>
  <Icon {name} {size} />
</button>

<style>
  .icon-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: var(--radius);
    color: var(--text-2);
    transition:
      background-color var(--motion-fast) var(--ease-enter),
      color var(--motion-fast) var(--ease-enter);
  }
  .icon-button:hover:not(:disabled) {
    background: var(--surface-3);
    color: var(--text);
  }
  .icon-button.active {
    background: var(--accent-subtle);
    color: var(--accent);
  }
  .icon-button:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
</style>

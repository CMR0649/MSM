<script lang="ts">
  import Icon from './Icon.svelte'
  import type { IconName } from '$lib/icons'
  import type { FullAutoFill } from 'svelte/elements'

  let {
    value = $bindable(''),
    label,
    type = 'text',
    placeholder = '',
    error = '',
    hint = '',
    autocomplete = 'off',
    name = '',
    disabled = false,
    required = false,
    icon,
    inputmode,
    maxlength,
    oninput,
    onchange,
    onkeydown,
  }: {
    value?: string
    label?: string
    type?: string
    placeholder?: string
    error?: string
    hint?: string
    autocomplete?: string
    name?: string
    disabled?: boolean
    required?: boolean
    icon?: IconName
    inputmode?: 'text' | 'numeric'
    maxlength?: number
    oninput?: (event: Event) => void
    onchange?: (event: Event) => void
    onkeydown?: (event: KeyboardEvent) => void
  } = $props()
</script>

<label class="field">
  {#if label}<span class="label">{label}{#if required}<span class="req">*</span>{/if}</span>{/if}
  <span class="wrap" class:invalid={!!error} class:disabled>
    {#if icon}<span class="leading"><Icon name={icon} size={16} /></span>{/if}
    <input
      {type}
      {name}
      {placeholder}
      autocomplete={autocomplete as FullAutoFill}
      {disabled}
      {required}
      {inputmode}
      {maxlength}
      bind:value
      {oninput}
      {onchange}
      {onkeydown}
      aria-invalid={!!error}
    />
  </span>
  {#if error}
    <span class="error">{error}</span>
  {:else if hint}
    <span class="hint">{hint}</span>
  {/if}
</label>

<style>
  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
  }
  .label {
    font-size: 12px;
    font-weight: 500;
    color: var(--text-2);
  }
  .req {
    color: var(--danger);
    margin-left: 2px;
  }
  .wrap {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 34px;
    padding: 0 10px;
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius);
    transition:
      border-color var(--motion-fast) var(--ease-enter),
      box-shadow var(--motion-fast) var(--ease-enter);
  }
  .wrap:focus-within {
    border-color: var(--accent);
    box-shadow: 0 0 0 1px var(--accent);
  }
  .wrap.invalid {
    border-color: var(--danger);
  }
  .wrap.disabled {
    opacity: 0.6;
  }
  .leading {
    color: var(--text-3);
    display: inline-flex;
  }
  input {
    flex: 1;
    min-width: 0;
    height: 100%;
    border: none;
    outline: none;
    background: transparent;
    font-size: 14px;
  }
  input::placeholder {
    color: var(--text-3);
  }
  .error {
    font-size: 12px;
    color: var(--danger);
  }
  .hint {
    font-size: 12px;
    color: var(--text-3);
  }
</style>

<script lang="ts">
  import Icon from './Icon.svelte'

  let {
    value = $bindable(''),
    options,
    label,
    disabled = false,
    onchange,
  }: {
    value?: string
    options: { value: string; label: string }[]
    label?: string
    disabled?: boolean
    onchange?: (event: Event) => void
  } = $props()
</script>

<label class="field">
  {#if label}<span class="label">{label}</span>{/if}
  <span class="wrap">
    <select bind:value {disabled} {onchange}>
      {#each options as option (option.value)}
        <option value={option.value}>{option.label}</option>
      {/each}
    </select>
    <span class="arrow"><Icon name="arrowDown" size={14} /></span>
  </span>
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
  .wrap {
    position: relative;
    display: flex;
    align-items: center;
    height: 34px;
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius);
  }
  .wrap:focus-within {
    border-color: var(--accent);
    box-shadow: 0 0 0 1px var(--accent);
  }
  select {
    appearance: none;
    width: 100%;
    height: 100%;
    padding: 0 32px 0 10px;
    border: none;
    outline: none;
    background: transparent;
    font-size: 14px;
    cursor: pointer;
  }
  .arrow {
    position: absolute;
    right: 9px;
    color: var(--text-3);
    pointer-events: none;
    display: inline-flex;
  }
</style>

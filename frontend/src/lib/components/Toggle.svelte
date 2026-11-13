<script lang="ts">
  let {
    checked = $bindable(false),
    label,
    description,
    disabled = false,
    onchange,
  }: {
    checked?: boolean
    label: string
    description?: string
    disabled?: boolean
    onchange?: (value: boolean) => void
  } = $props()
</script>

<label class="toggle" class:disabled>
  <input
    type="checkbox"
    bind:checked
    {disabled}
    onchange={() => onchange?.(checked)}
  />
  <span class="track" aria-hidden="true"><span class="thumb"></span></span>
  <span class="copy">
    <span class="label">{label}</span>
    {#if description}<span class="description">{description}</span>{/if}
  </span>
</label>

<style>
  .toggle {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    cursor: pointer;
    user-select: none;
  }
  .toggle.disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  input {
    position: absolute;
    opacity: 0;
    width: 0;
    height: 0;
  }
  .track {
    position: relative;
    flex: none;
    width: 36px;
    height: 20px;
    margin-top: 1px;
    border-radius: 999px;
    background: var(--border-strong);
    transition: background-color var(--motion-fast) var(--ease-enter);
  }
  .thumb {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.25);
    transition: transform var(--motion-fast) var(--ease-enter);
  }
  input:checked + .track {
    background: var(--accent);
  }
  input:checked + .track .thumb {
    transform: translateX(16px);
  }
  input:focus-visible + .track {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .copy {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .label {
    font-size: 14px;
  }
  .description {
    font-size: 12px;
    color: var(--text-3);
  }
</style>

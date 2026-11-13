<script lang="ts">
import { icons } from '$lib/icons'
  import type { IconName } from '$lib/icons'

type Props = {
  name: IconName
  size?: number
  strokeWidth?: number
  label?: string
}

let { name, size = 18, strokeWidth = 4, label }: Props = $props()
const svg = $derived(icons[name]({ size, strokeWidth, fill: 'currentColor', theme: 'outline' }))
</script>

{#if label}
  <span class="icon" role="img" aria-label={label}>{@html svg}</span>
{:else}
  <span class="icon" aria-hidden="true">{@html svg}</span>
{/if}

<style>
  .icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    line-height: 0;
  }
</style>

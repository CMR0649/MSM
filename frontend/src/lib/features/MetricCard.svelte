<script lang="ts">
  import Icon from '$lib/components/Icon.svelte'
  import Skeleton from '$lib/components/Skeleton.svelte'
  import Sparkline from './Sparkline.svelte'
  import type { IconName } from '$lib/icons'

  let {
    label,
    value,
    unit,
    icon,
    colorVar = '--accent',
    series = [],
    footnote,
    loading = false,
  }: {
    label: string
    value: string
    unit?: string
    icon: IconName
    colorVar?: string
    series?: number[]
    footnote?: string
    loading?: boolean
  } = $props()
</script>

<div class="metric">
  <div class="head">
    <span class="icon"><Icon name={icon} size={15} /></span>
    <span class="label">{label}</span>
  </div>
  {#if loading}
    <Skeleton height="26px" width="60%" radius="3px" />
    <div class="spark"><Skeleton height="28px" radius="3px" /></div>
  {:else}
    <div class="value">
      {value}{#if unit}<span class="unit">{unit}</span>{/if}
    </div>
    {#if series.length}
      <div class="spark">
        <Sparkline values={series} {colorVar} height={28} />
      </div>
    {:else}
      <div class="spark-empty"></div>
    {/if}
  {/if}
  {#if footnote}<div class="footnote">{footnote}</div>{/if}
</div>

<style>
  .metric {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
    padding: 14px 16px 10px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
  }
  .head {
    display: flex;
    align-items: center;
    gap: 7px;
    color: var(--text-2);
    font-size: 12px;
  }
  .icon {
    display: inline-flex;
    color: var(--text-3);
  }
  .label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .value {
    font-size: 26px;
    font-weight: 500;
    line-height: 1.15;
    letter-spacing: -0.01em;
    font-variant-numeric: tabular-nums;
  }
  .unit {
    margin-left: 4px;
    font-size: 12px;
    font-weight: 400;
    color: var(--text-3);
  }
  .spark {
    height: 28px;
    margin-top: 2px;
  }
  .spark-empty {
    height: 28px;
    margin-top: 2px;
  }
  .footnote {
    font-size: 11px;
    color: var(--text-3);
  }
</style>

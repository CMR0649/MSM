<script lang="ts">
  import uPlot from 'uplot'
  import 'uplot/dist/uPlot.min.css'
  import { untrack } from 'svelte'
  import { theme } from '$lib/stores/theme.svelte'
  import { formatAxisTime } from '$lib/format'

  type Series = { label: string; data: (number | null)[]; colorVar: string }

  let {
    times = [],
    series = [],
    range = '1h',
    height = 220,
    yFormat,
  }: {
    times?: number[]
    series?: Series[]
    range?: string
    height?: number
    yFormat?: (value: number) => string
  } = $props()

  let host = $state<HTMLDivElement | null>(null)
  let chart: uPlot | null = null

  function cssVar(name: string): string {
    return getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  }

  function alpha(hex: string, a: number): string {
    const value = hex.replace('#', '')
    if (value.length !== 6) return hex
    const r = parseInt(value.slice(0, 2), 16)
    const g = parseInt(value.slice(2, 4), 16)
    const b = parseInt(value.slice(4, 6), 16)
    return `rgba(${r}, ${g}, ${b}, ${a})`
  }

  function data(): uPlot.AlignedData {
    return [times.slice(), ...series.map((s) => s.data.slice())] as uPlot.AlignedData
  }

  function create() {
    if (!host) return
    chart?.destroy()
    chart = null
    const width = Math.max(240, host.clientWidth)
    const text = cssVar('--text-3') || '#8a8a8a'
    const border = cssVar('--border') || '#e3e3e3'
    const opts: uPlot.Options = {
      width,
      height,
      padding: [8, 10, 0, 0],
      legend: { show: false },
      cursor: {
        show: true,
        drag: { setScale: false },
        points: { size: 6 },
      },
      scales: { x: { time: true } },
      series: [
        {},
        ...series.map((s, index) => ({
          label: s.label,
          stroke: cssVar(s.colorVar),
          width: 2,
          fill: index === 0 ? alpha(cssVar(s.colorVar), 0.09) : undefined,
          points: { show: false },
        })),
      ],
      axes: [
        {
          stroke: text,
          grid: { stroke: border, width: 1 },
          ticks: { stroke: border, width: 1, size: 3 },
          font: '11px "Maple Mono", monospace',
          values: (_u, splits) => splits.map((v) => formatAxisTime(v, range)),
        },
        {
          stroke: text,
          grid: { stroke: border, width: 1 },
          ticks: { show: false },
          font: '11px "Maple Mono", monospace',
          size: 48,
          values: (_u, splits) =>
            splits.map((v) => (yFormat ? yFormat(v) : Number(v).toLocaleString('zh-CN'))),
        },
      ],
    }
    chart = new uPlot(opts, untrack(data), host)
  }

  $effect(() => {
    // Recreate when the theme or axis configuration changes. Data updates are
    // applied by the effect below without rebuilding the chart.
    theme.resolved
    range
    height
    if (!host) return
    const target = host
    const observer = new ResizeObserver(() => {
      if (chart) chart.setSize({ width: Math.max(240, target.clientWidth), height })
    })
    observer.observe(target)
    untrack(create)
    return () => {
      observer.disconnect()
      chart?.destroy()
      chart = null
    }
  })

  $effect(() => {
    // Touch both arrays so the effect reruns when either changes.
    times
    series
    if (chart) {
      const next = untrack(data)
      chart.setData(next, true)
    }
  })
</script>

<div class="chart" bind:this={host} style:height="{height}px"></div>

<style>
  .chart {
    width: 100%;
    min-width: 0;
  }
  .chart :global(.u-legend) {
    display: none;
  }
</style>

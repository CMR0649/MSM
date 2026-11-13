<script lang="ts">
  let {
    values,
    colorVar = '--accent',
    height = 30,
  }: { values: number[]; colorVar?: string; height?: number } = $props()

  const W = 100
  const path = $derived.by(() => {
    const data = values.length ? values : [0, 0]
    const min = Math.min(...data)
    const max = Math.max(...data)
    const span = max - min || 1
    const step = W / Math.max(1, data.length - 1)
    const points = data.map((v, i) => {
      const x = i * step
      const y = height - 3 - ((v - min) / span) * (height - 6)
      return [x, y] as const
    })
    const line = points.map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${x.toFixed(2)},${y.toFixed(2)}`).join(' ')
    const area = `${line} L${W},${height} L0,${height} Z`
    return { line, area }
  })
</script>

<svg viewBox="0 0 {W} {height}" preserveAspectRatio="none" style:height="{height}px" aria-hidden="true">
  <path d={path.area} fill="var({colorVar})" opacity="0.12" />
  <path
    d={path.line}
    fill="none"
    stroke="var({colorVar})"
    stroke-width="1.5"
    vector-effect="non-scaling-stroke"
    stroke-linejoin="round"
  />
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    overflow: visible;
  }
</style>

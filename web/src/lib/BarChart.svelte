<script lang="ts" module>
  export interface Bar {
    label: string
    value: number
    /** Lines for the tooltip, the first one is emphasised. */
    details: string[]
    /** Drawn lighter because the figure is still incomplete. */
    faded?: boolean
    /** A second bar on the left for comparison, null if unknown. */
    before?: number | null
  }
</script>

<script lang="ts">
  import { num } from './i18n.svelte'

  let { bars, title, legend }: { bars: Bar[]; title: string; legend?: { before: string; now: string } } = $props()

  const height = 230
  const top = 14
  const bottom = 26
  const right = 12 // room for the last label
  let width = $state(0)
  let active = $state<number | null>(null)

  /** Rounds up to a step that gives three or four clean gridlines. */
  function step(range: number): number {
    const raw = range / 3
    const power = 10 ** Math.floor(Math.log10(raw))
    return [1, 2, 2.5, 5, 10].find((s) => s * power >= raw)! * power
  }

  const scale = $derived.by(() => {
    const max = Math.max(0, ...bars.flatMap((b) => [b.value, b.before ?? 0]))
    const min = Math.min(0, ...bars.flatMap((b) => [b.value, b.before ?? 0]))
    const size = max > min ? step(max - min) : 1
    const low = Math.floor(min / size) * size
    const high = Math.max(size, Math.ceil(max / size) * size)
    const ticks = Array.from({ length: Math.round((high - low) / size) + 1 }, (_, i) => low + i * size)
    const y = (v: number) => top + ((high - v) / (high - low)) * (height - top - bottom)
    return { ticks, y }
  })
  const left = $derived(Math.max(...scale.ticks.map((v) => num(v).length)) * 7 + 10)
  const band = $derived((width - left - right) / bars.length)
  const paired = $derived(bars.some((b) => b.before !== undefined))
  const barWidth = $derived(Math.min(paired ? 18 : 24, Math.max(2, paired ? (band - 6) / 2 : band - 2)))
  const center = (i: number) => left + band * (i + 0.5)
  // Keep the newest label and drop others until they fit.
  const every = $derived(Math.max(1, Math.ceil((Math.max(...bars.map((b) => b.label.length)) * 6.6 + 8) / band)))

  function shape(value: number, i: number, side: -1 | 0 | 1 = 0): string {
    const x = center(i) - barWidth / 2 + side * (barWidth / 2 + 1)
    const base = scale.y(0)
    const end = scale.y(value)
    const r = Math.min(4, barWidth / 2, Math.abs(end - base))
    const s = value >= 0 ? 1 : -1
    return `M${x} ${base}V${end + s * r}q0 ${-s * r} ${r} ${-s * r}h${barWidth - 2 * r}q${r} 0 ${r} ${s * r}V${base}Z`
  }

  function move(e: PointerEvent) {
    const x = e.clientX - (e.currentTarget as Element).getBoundingClientRect().left - left
    active = Math.min(bars.length - 1, Math.max(0, Math.floor(x / band)))
  }

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') active = null
    else if (e.key === 'ArrowRight') active = Math.min(bars.length - 1, (active ?? -1) + 1)
    else if (e.key === 'ArrowLeft') active = Math.max(0, (active ?? bars.length) - 1)
    else return
    e.preventDefault()
  }
</script>

<figure>
  <figcaption>
    {title}
    {#if legend}
      <span class="legend"><i class="faded"></i>{legend.before}<i></i>{legend.now}</span>
    {/if}
  </figcaption>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div
    class="plot"
    bind:clientWidth={width}
    role="group"
    aria-label={title}
    tabindex="0"
    onpointermove={move}
    onpointerdown={move}
    onpointerleave={() => (active = null)}
    onkeydown={key}
    onblur={() => (active = null)}
  >
    {#if width > 0}
      <svg {width} {height} aria-hidden="true">
        {#each scale.ticks as tick (tick)}
          <line class={{ zero: tick === 0 }} x1={left} x2={width} y1={scale.y(tick)} y2={scale.y(tick)} />
          <text x={left - 8} y={scale.y(tick)} dy="0.32em" text-anchor="end">{num(tick)}</text>
        {/each}
        {#each bars as bar, i (i)}
          {#if bar.before != null}
            <path d={shape(bar.before, i, -1)} class={{ faded: true, dim: active !== null && active !== i }} />
          {/if}
          <path d={shape(bar.value, i, paired ? 1 : 0)} class={{ faded: bar.faded, dim: active !== null && active !== i }} />
          {#if (bars.length - 1 - i) % every === 0}
            <text x={center(i)} y={height - 6} text-anchor="middle">{bar.label}</text>
          {/if}
        {/each}
      </svg>
      {#if active !== null && bars[active]}
        <div class="tip" role="status" style:left="{Math.min(Math.max(center(active), 80), width - 80)}px">
          {#each bars[active].details as line, i (i)}
            <div class={{ strong: i === 0 }}>{line}</div>
          {/each}
        </div>
      {/if}
    {/if}
  </div>
</figure>

<style>
  figure {
    margin: 0;
  }
  figcaption {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0.25rem 1rem;
    margin-bottom: 0.5rem;
    color: var(--muted);
    font-size: 0.875rem;
  }
  .legend {
    display: flex;
    align-items: center;
    gap: 0.375rem;
  }
  .legend i {
    width: 10px;
    height: 10px;
    border-radius: 3px;
    background: var(--data);
  }
  .legend i.faded {
    background: var(--data-faded);
  }
  .legend i:last-of-type {
    margin-left: 0.5rem;
  }
  .plot {
    position: relative;
    height: 230px;
    border-radius: 6px;
    touch-action: pan-y;
  }
  svg {
    display: block;
    position: absolute;
  }
  line {
    stroke: var(--line);
  }
  line.zero {
    stroke: var(--line-strong);
  }
  text {
    fill: var(--muted);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  path {
    fill: var(--data);
  }
  path.faded {
    fill: var(--data-faded);
  }
  path.dim {
    opacity: 0.45;
  }
  .tip {
    position: absolute;
    top: 0;
    width: 160px;
    transform: translateX(-50%);
    padding: 0.5rem 0.625rem;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--surface);
    box-shadow: 0 4px 16px rgb(0 0 0 / 0.14);
    font-size: 0.8125rem;
    line-height: 1.4;
    pointer-events: none;
  }
  .strong {
    font-weight: 600;
  }
</style>

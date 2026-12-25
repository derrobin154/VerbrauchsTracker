<script lang="ts">
  import { num, signed } from './i18n.svelte'

  // Shown without good or bad colors, as more can be welcome, for example with
  // a meter for solar power.
  let { value, pct, unit = '' }: { value: number | null; pct: number | null; unit?: string } = $props()
</script>

{#if value === null}
  <span class="muted">–</span>
{:else}
  <span class="change">
    <span aria-hidden="true">{value > 0 ? '↑' : value < 0 ? '↓' : '→'}</span>
    {signed(value)}{unit ? ' ' + unit : ''}
    {#if pct !== null}<span class="muted pct">({num(Math.abs(pct), 1)} %)</span>{/if}
  </span>
{/if}

<style>
  .change {
    white-space: nowrap;
  }
</style>

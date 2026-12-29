<script lang="ts">
  import type { Meter } from './api'
  import { day, money, t } from './i18n.svelte'

  let { meter }: { meter: Meter } = $props()

  const f = $derived(meter.forecast!)
  const max = $derived(Math.max(f.cost, f.payments, 1))
  const share = (value: number) => `${(Math.max(0, value) / max) * 100}%`
</script>

<section class="panel">
  <div class="head">
    <h2>{t(f.difference > 0 ? 'extraPayment' : 'credit', { value: money(Math.abs(f.difference), 0) })}</h2>
    <span class="muted">{t('billingYear', { from: day(f.from), to: day(f.to) })}</span>
  </div>
  <div class="row">
    <p>{t('expectedCost')}</p>
    <strong>{money(f.cost, 0)}</strong>
    <div class="track" aria-hidden="true">
      <div class="faded" style:width={share(f.cost)}></div>
      <div class="data" style:width={share(f.cost_so_far)}></div>
    </div>
    {#if f.until}<small>{t('costSoFar', { value: money(f.cost_so_far), date: day(f.until) })}</small>{/if}
  </div>
  <div class="row">
    <p>{t('paymentsSum')}</p>
    <strong>{money(f.payments, 0)}</strong>
    <div class="track" aria-hidden="true"><div class="paid" style:width={share(f.payments)}></div></div>
    <small>{t('paymentsDetail', { n: meter.payments_per_year, value: money(meter.payment) })}</small>
  </div>
  <p class="muted note">
    {t('suggested', { value: money(f.suggested_payment, 0) })}
    {t(f.basis === 'last_year' ? 'basisLastYear' : 'basisAverage')}
  </p>
</section>

<style>
  .row {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 0.25rem 1rem;
    margin-top: 1rem;
  }
  .track,
  small {
    grid-column: 1 / -1;
  }
  .track {
    position: relative;
    height: 12px;
  }
  .track div {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: 4px;
  }
  .faded {
    background: var(--data-faded);
  }
  .data {
    background: var(--data);
  }
  .paid {
    background: var(--muted);
  }
  .note {
    margin-top: 1rem;
    font-size: 0.875rem;
  }
</style>

<script lang="ts">
  import { get, type Meter } from '../lib/api'
  import Change from '../lib/Change.svelte'
  import Icon from '../lib/Icon.svelte'
  import MeterForm from '../lib/MeterForm.svelte'
  import ReadingForm from '../lib/ReadingForm.svelte'
  import { day, errorText, kindName, money, num, t, today } from '../lib/i18n.svelte'
  import { go } from '../lib/state.svelte'

  let meters = $state<Meter[] | null>(null)
  let error = $state('')
  let adding = $state(false)
  let reading = $state<Meter | null>(null)

  async function load() {
    error = ''
    try {
      meters = await get<Meter[]>('/meters')
    } catch (e) {
      error = errorText(e)
    }
  }
  load()

  // Due meters first, otherwise in the order of the server.
  const active = $derived((meters ?? []).filter((m) => !m.archived).sort((a, b) => Number(b.due) - Number(a.due)))
  const archived = $derived((meters ?? []).filter((m) => m.archived))
  const due = $derived(active.filter((m) => m.due).length)

  const high = $derived(active.filter((m) => m.recent.at(-1)?.high).length)

  function status(m: Meter): string {
    if (!m.next_due) return t('noReadings')
    if (!m.due) return t('nextDue', { date: day(m.next_due, 'short') })
    return m.next_due === today() ? t('dueToday') : t('dueSince', { date: day(m.next_due) })
  }

  function heights(m: Meter): number[] {
    const max = Math.max(...m.recent.map((p) => p.consumption))
    return m.recent.map((p) => (max > 0 ? Math.max(2, (p.consumption / max) * 36) : 2))
  }
</script>

{#if error}
  <p class="error" role="alert">{error}</p>
  <button onclick={load}>{t('retry')}</button>
{:else if meters === null}
  <p class="muted">{t('loading')}</p>
{:else if meters.length === 0}
  <div class="empty">
    <Icon name="gauge" />
    <h1>{t('noMeters')}</h1>
    <p class="muted">{t('noMetersText')}</p>
    <button class="primary" onclick={() => (adding = true)}><Icon name="plus" />{t('addMeter')}</button>
  </div>
{:else}
  <div class="stack">
    <div class="head">
      <div>
        <h1>{t('overview')}</h1>
        <p class="muted">{due === 0 ? t('dueNone') : due === 1 ? t('dueOne') : t('dueMany', { n: due })}
          {high === 0 ? '' : high === 1 ? t('highOne') : t('highMany', { n: high })}</p>
      </div>
      <button onclick={() => (adding = true)}><Icon name="plus" />{t('addMeter')}</button>
    </div>
    <ul class="cards">
      {#each active as m (m.id)}
        {const latest = $derived(m.recent.at(-1))}
        <li class={['panel', { framed: m.color }]} style:--frame={m.color || null}>
          <div class="title">
            <Icon name={m.kind} />
            <div>
              <h2><a href="#/meters/{m.id}">{m.name}</a></h2>
              <p class="muted small">{[kindName(m.kind), m.location].filter(Boolean).join(', ')}</p>
            </div>
            {#if latest?.high}<span class="badge due">{t('high')}</span>{/if}
            {#if m.due}<span class="badge due">{t('due')}</span>{/if}
          </div>
          {#if latest}
            <div class="figures">
              <div>
                <p class="big">{num(latest.consumption)} <span>{m.unit}</span></p>
                {#if latest.cost !== null}<p class="cost">{money(latest.cost)}</p>{/if}
                <p class="small"><Change value={latest.change} pct={latest.change_pct} unit={m.unit} /></p>
                <p class="muted small">{day(latest.from, 'short')} – {day(latest.to)}</p>
              </div>
              <svg width={m.recent.length * 9 - 3} height="36" aria-hidden="true">
                {#each heights(m) as h, i (i)}
                  <rect x={i * 9} y={36 - h} width="6" height={h} rx="1.5" class={{ last: i === m.recent.length - 1 }} />
                {/each}
              </svg>
            </div>
            {#if latest.last_year_change !== null}
              <p class="small year">
                <span class="muted">{t('changeToLastYear')}</span>
                <Change value={latest.last_year_change} pct={latest.last_year_change_pct} unit={m.unit} />
              </p>
            {/if}
          {:else}
            <p class="muted">{m.last_reading ? t('oneReading') : t('noReadings')}</p>
          {/if}
          {#if m.forecast}
            {const extra = $derived(m.forecast.difference > 0)}
            <p>
              <span class={['badge', { due: extra }]}
                >{t(extra ? 'extraPayment' : 'credit', { value: money(Math.abs(m.forecast.difference), 0) })}</span
              >
            </p>
          {/if}
          <div class="foot">
            <span class="muted small">{m.last_reading ? status(m) : t(m.interval)}</span>
            <button class={{ primary: m.due }} onclick={() => (reading = m)}>{t('read')}</button>
          </div>
        </li>
      {/each}
    </ul>
    {#if archived.length}
      <details>
        <summary>{t('archivedMeters', { n: archived.length })}</summary>
        <ul class="list">
          {#each archived as m (m.id)}
            <li><a href="#/meters/{m.id}">{m.name}</a><span class="muted">{kindName(m.kind)}</span></li>
          {/each}
        </ul>
      </details>
    {/if}
  </div>
{/if}

{#if adding}
  <MeterForm onclose={() => (adding = false)} onsaved={(m) => go(`/meters/${m.id}`)} />
{/if}
{#if reading}
  <ReadingForm
    meter={reading}
    onclose={() => (reading = null)}
    onsaved={() => {
      reading = null
      load()
    }}
  />
{/if}

<style>
  .empty {
    display: grid;
    justify-items: center;
    gap: 0.75rem;
    max-width: 24rem;
    margin: 18dvh auto 0;
    text-align: center;
  }
  .empty > :global(svg) {
    width: 48px;
    height: 48px;
    color: var(--muted);
    stroke-width: 1.3;
  }
  .empty button {
    margin-top: 0.75rem;
  }
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 19rem), 1fr));
    gap: 1rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .panel {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 1rem;
    min-width: 0;
  }
  .title {
    display: flex;
    gap: 0.75rem;
  }
  .title > :global(svg) {
    margin-top: 1px;
    color: var(--muted);
  }
  .title > div {
    flex: 1;
    min-width: 0;
  }
  .title .badge {
    align-self: flex-start;
  }
  h2 a {
    color: inherit;
    text-decoration: none;
  }
  /* The whole card opens the meter, the button stays above this layer. */
  h2 a::after {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: 14px;
  }
  h2 a:focus-visible {
    outline: none;
  }
  h2 a:focus-visible::after {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .panel:not(.framed):hover {
    border-color: var(--line-strong);
  }
  .small {
    font-size: 0.875rem;
  }
  .figures {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 1rem;
  }
  .figures svg {
    flex: none;
  }
  .year {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0 1rem;
    padding-top: 0.75rem;
    border-top: 1px solid var(--line);
  }
  .big {
    font-size: 1.75rem;
    font-weight: 650;
    line-height: 1.2;
    letter-spacing: -0.02em;
  }
  .big span {
    color: var(--muted);
    font-size: 1rem;
    font-weight: 500;
    letter-spacing: 0;
  }
  .cost {
    font-weight: 550;
  }
  rect {
    fill: var(--data-faded);
  }
  rect.last {
    fill: var(--data);
  }
  .foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    margin-top: auto;
  }
  .foot button {
    position: relative;
  }
  summary {
    padding: 0.5rem 0;
    color: var(--muted);
    cursor: pointer;
  }
</style>

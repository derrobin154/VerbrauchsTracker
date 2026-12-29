<script lang="ts">
  import { get, type Meter, type MeterReport } from '../lib/api'
  import Change from '../lib/Change.svelte'
  import Icon from '../lib/Icon.svelte'
  import { errorText, kindName, locale, money, num, t } from '../lib/i18n.svelte'

  let report = $state<MeterReport[] | null>(null)
  let meters = $state<Meter[]>([])
  let year = $state('')
  let error = $state('')
  let filter = $state({ meter: '', from: '', to: '' })

  async function load() {
    try {
      ;[report, meters] = await Promise.all([get<MeterReport[]>('/reports/yearly'), get<Meter[]>('/meters')])
      year = String(years[0] ?? '')
    } catch (e) {
      error = errorText(e)
    }
  }

  const years = $derived([...new Set((report ?? []).flatMap((m) => m.years.map((y) => y.year)))].sort((a, b) => b - a))
  const rows = $derived(
    (report ?? []).flatMap((m) =>
      m.years
        .filter((y) => !year || y.year === Number(year))
        .toReversed()
        .map((y) => ({ meter: m, y })),
    ),
  )
  const priced = $derived(rows.some(({ y }) => y.cost !== null))
  load()

  function url(name: string, params: Record<string, string>) {
    const query = new URLSearchParams({ lang: locale.lang })
    for (const [k, v] of Object.entries(params)) if (v) query.set(k, v)
    return `/api/v1/export/${name}?${query}`
  }
</script>

{#snippet downloads(name: string, params: Record<string, string>)}
  <div class="buttons">
    {#each ['csv', 'pdf'] as format (format)}
      <a
        class="button"
        download
        aria-label={t('download', { format: format.toUpperCase() })}
        href={url(`${name}.${format}`, params)}><Icon name="download" />{format.toUpperCase()}</a
      >
    {/each}
  </div>
{/snippet}

<div class="stack">
  <h1>{t('reports')}</h1>
  {#if error}
    <p class="error" role="alert">{error}</p>
  {:else if report === null}
    <p class="muted">{t('loading')}</p>
  {:else}
    <section class="panel">
      <div class="head">
        <h2>{t('yearlyTitle')}</h2>
        {#if years.length}
          <div class="buttons">
            <select bind:value={year} aria-label={t('year')}>
              {#each years as y (y)}<option value={String(y)}>{y}</option>{/each}
              <option value="">{t('allYears')}</option>
            </select>
            {@render downloads('yearly', { year })}
          </div>
        {/if}
      </div>
      {#if years.length}
        <table>
          <thead>
            <tr>
              <th>{t('meter')}</th>
              <th class="r">{t('consumption')}</th>
              {#if priced}<th class="r wide">{t('costs')}</th>{/if}
              <th class="r wide">{t('dailyAverage')}</th>
              <th class="r">{t('change')}</th>
            </tr>
          </thead>
          <tbody>
            {#each rows as { meter, y } (`${meter.meter_id}-${y.year}`)}
              <tr>
                <td>
                  <a href="#/meters/{meter.meter_id}">{meter.name}</a>{year ? '' : ` ${y.year}`}
                  <small
                    >{y.complete ? kindName(meter.kind) : t('incompleteDays', { n: y.days_covered })}</small
                  >
                </td>
                <td class="r nowrap"><strong>{num(y.consumption)}</strong> {meter.unit}{#if y.cost !== null}<small class="narrow">{money(y.cost)}</small>{/if}</td>
                {#if priced}<td class="r wide nowrap">{y.cost === null ? '–' : money(y.cost)}</td>{/if}
                <td class="r wide">{num(y.per_day)} {meter.unit}</td>
                <td class="r change"><Change value={y.change} pct={y.change_pct} /></td>
              </tr>
            {/each}
          </tbody>
        </table>
        <p class="note">{t('yearlyNote')}</p>
      {:else}
        <p class="muted">{t('noYears')}</p>
      {/if}
    </section>

    {#if meters.length}
      <section class="panel">
        <h2>{t('exportReadings')}</h2>
        <div class="filters">
          <label
            >{t('meter')}<select bind:value={filter.meter}>
              <option value="">{t('allMeters')}</option>
              {#each meters as m (m.id)}<option value={String(m.id)}>{m.name}</option>{/each}
            </select></label
          >
          <label>{t('from')}<input type="date" bind:value={filter.from} max={filter.to || undefined} /></label>
          <label>{t('to')}<input type="date" bind:value={filter.to} min={filter.from || undefined} /></label>
        </div>
        {@render downloads('readings', { meter_id: filter.meter, from: filter.from, to: filter.to })}
      </section>
    {/if}
  {/if}
</div>

<style>
  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.625rem;
  }
  .buttons select {
    width: auto;
    min-height: 44px;
  }
  table {
    margin-top: 0.5rem;
  }
  .nowrap {
    white-space: nowrap;
  }
  td small {
    display: block;
  }
  td .narrow {
    display: none;
  }
  .note {
    margin-top: 0.75rem;
    color: var(--muted);
    font-size: 0.875rem;
  }
  .filters {
    display: grid;
    grid-template-columns: 2fr 1fr 1fr;
    gap: 1rem;
    margin: 1rem 0;
  }
  @media (max-width: 44rem) {
    .wide {
      display: none;
    }
    td .narrow {
      display: block;
    }
    .filters {
      grid-template-columns: 1fr 1fr;
    }
    .filters > :first-child {
      grid-column: 1 / -1;
    }
    .change :global(.pct) {
      display: block;
    }
    th,
    td {
      padding-left: 0.375rem;
      padding-right: 0.375rem;
    }
  }
</style>

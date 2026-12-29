<script lang="ts">
  import { del, get, type Meter, type Period, type Reading, type Year } from '../lib/api'
  import Budget from '../lib/Budget.svelte'
  import BarChart, { type Bar } from '../lib/BarChart.svelte'
  import Change from '../lib/Change.svelte'
  import Confirm from '../lib/Confirm.svelte'
  import Dialog from '../lib/Dialog.svelte'
  import Icon from '../lib/Icon.svelte'
  import ImportForm from '../lib/ImportForm.svelte'
  import MeterForm from '../lib/MeterForm.svelte'
  import ReadingForm from '../lib/ReadingForm.svelte'
  import { day, dayCount, errorText, kindName, locale, money, monthYear, num, signed, t } from '../lib/i18n.svelte'
  import { go } from '../lib/state.svelte'

  let { id }: { id: number } = $props()

  let meter = $state<Meter | null>(null)
  let readings = $state<Reading[]>([])
  let years = $state<Year[]>([])
  let error = $state('')
  let view = $state<'periods' | 'lastYear' | 'years'>('periods')
  let dialog = $state<'read' | 'edit' | 'import' | 'delete' | null>(null)
  let editing = $state<Reading | null>(null)
  let removing = $state<Reading | null>(null)
  let photo = $state<{ id: number; date: string } | null>(null)

  async function load() {
    error = ''
    try {
      const [m, r, y] = await Promise.all([
        get<Meter>(`/meters/${id}`),
        get<Reading[]>(`/meters/${id}/readings`),
        get<Year[]>(`/meters/${id}/years`),
      ])
      meter = m
      readings = r
      years = y
    } catch (e) {
      error = errorText(e)
    }
  }
  load()

  function reload() {
    dialog = editing = removing = null
    load()
  }

  const latest = $derived(readings[0]?.period)
  const priced = $derived(meter !== null && meter.cost_mode !== 'none')
  const unit = $derived(meter?.unit ?? '')
  // For yearly readings the years already are this comparison.
  const comparable = $derived(meter?.interval !== 'yearly' && readings.some((r) => r.period?.last_year != null))
  const above = (p: Period) => num((p.consumption / p.usual! - 1) * 100, 0)

  const bars = $derived.by((): Bar[] => {
    if (view === 'years') {
      return years.map((y) => ({
        label: String(y.year),
        value: y.consumption,
        faded: !y.complete,
        details: [
          `${num(y.consumption)} ${unit}`,
          String(y.year),
          y.complete
            ? t('perDay', { value: `${num(y.per_day)} ${unit}` })
            : t('incompleteDays', { n: y.days_covered }),
          ...(y.cost === null ? [] : [money(y.cost)]),
          ...(y.change === null ? [] : [`${signed(y.change)} ${unit}`]),
        ],
      }))
    }
    const label = (p: { to: string }) =>
      meter?.interval === 'weekly' ? day(p.to, 'short') : meter?.interval === 'yearly' ? p.to.slice(0, 4) : monthYear(p.to)
    return readings
      .flatMap((r) => (r.period ? [r.period] : []))
      .slice(0, view === 'lastYear' ? 12 : 24)
      .reverse()
      .map((p) => ({
        label: label(p),
        value: p.consumption,
        before: view === 'lastYear' ? p.last_year : undefined,
        details: [
          `${num(p.consumption)} ${unit}`,
          ...(p.cost === null ? [] : [money(p.cost)]),
          `${day(p.from, 'short')} – ${day(p.to)}`,
          ...(view === 'periods'
            ? [t('perDay', { value: `${num(p.per_day)} ${unit}` })]
            : p.last_year === null
              ? [t('noLastYear')]
              : [
                  t('lastYearValue', { value: `${num(p.last_year)} ${unit}` }),
                  `${signed(p.last_year_change!)} ${unit}` +
                    (p.last_year_change_pct === null ? '' : ` (${signed(p.last_year_change_pct, 1)} %)`),
                ]),
          ...(p.high ? [t('moreThanUsual', { pct: above(p) })] : []),
        ],
      }))
  })
</script>

<a class="back" href="#/"><Icon name="back" />{t('overview')}</a>

{#if error}
  <p class="error" role="alert">{error}</p>
{:else if !meter}
  <p class="muted">{t('loading')}</p>
{:else}
  <div class="stack">
    <div class="head">
      <div>
        <h1>{meter.name}</h1>
        <p class="muted">
          {[kindName(meter.kind), meter.location, meter.serial, t(meter.interval)].filter(Boolean).join(' · ')}
          {#if meter.archived}<span class="badge">{t('archived')}</span>{/if}
        </p>
      </div>
      <div class="buttons">
        <button onclick={() => (dialog = 'edit')}><Icon name="edit" />{t('edit')}</button>
        <button class="primary" onclick={() => (dialog = 'read')}><Icon name="plus" />{t('read')}</button>
      </div>
    </div>

    {#if latest?.high && !meter.archived}
      <div class="warning high" role="status">
        <Icon name="warning" />
        <div>
          <strong>{t('highTitle')}</strong>
          <p>
            {t(meter.kind === 'water' ? 'highText' : 'highTextOther', {
              value: `${num(latest.consumption)} ${unit}`,
              pct: above(latest),
              usual: `${num(latest.usual!, latest.usual! >= 10 ? 0 : 2)} ${unit}`,
            })}
          </p>
        </div>
      </div>
    {/if}
    {#if latest}
      <dl class={['panel', { framed: meter.color, four: comparable }]} style:--frame={meter.color || null}>
        <div>
          <dt>{t('lastPeriod')}</dt>
          <dd>{num(latest.consumption)} <span>{unit}</span></dd>
          {#if latest.cost !== null}<p class="cost">{money(latest.cost)}</p>{/if}
          <p>{day(latest.from, 'short')} – {day(latest.to)}, {dayCount(latest.days)}</p>
        </div>
        <div>
          <dt>{t('changeToBefore')}</dt>
          <dd>
            {#if latest.change === null}–{:else}{signed(latest.change)} <span>{unit}</span>{/if}
          </dd>
          <p>{latest.change_pct === null ? '' : signed(latest.change_pct, 1) + ' %'}</p>
        </div>
        {#if comparable}
          <div>
            <dt>{t('changeToLastYear')}</dt>
            <dd>
              {#if latest.last_year_change === null}–{:else}{signed(latest.last_year_change)} <span>{unit}</span>{/if}
            </dd>
            <p>
              {latest.last_year === null
                ? t('noLastYear')
                : latest.last_year_change_pct === null
                  ? ''
                  : signed(latest.last_year_change_pct, 1) + ' %'}
            </p>
          </div>
        {/if}
        <div>
          <dt>{t('dailyAverage')}</dt>
          <dd>{num(latest.per_day)} <span>{unit}</span></dd>
          <p>{latest.per_day_change_pct === null ? '' : signed(latest.per_day_change_pct, 1) + ' %'}</p>
        </div>
      </dl>
      {#if meter.forecast}<Budget {meter} />{/if}
      <section class="panel">
        <div class="head chart-head">
          <h2>{t('consumption')}</h2>
          <div class="segments">
            <button aria-pressed={view === 'periods'} onclick={() => (view = 'periods')}>{t('periods')}</button>
            {#if comparable}
              <button aria-pressed={view === 'lastYear'} onclick={() => (view = 'lastYear')}>{t('lastYear')}</button>
            {/if}
            <button aria-pressed={view === 'years'} onclick={() => (view = 'years')}>{t('years')}</button>
          </div>
        </div>
        <BarChart
          {bars}
          title={t(view === 'years' ? 'chartYears' : view === 'lastYear' ? 'chartLastYear' : 'chartPeriods', { unit })}
          legend={view === 'lastYear' ? { before: t('lastYear'), now: t('thisYear') } : undefined}
        />
      </section>
    {:else}
      <p class={['panel', 'muted', { framed: meter.color }]} style:--frame={meter.color || null}>{readings.length ? t('oneReading') : t('noReadings')}</p>
    {/if}
    {#if !readings.length}
      <div><button onclick={() => (dialog = 'import')}><Icon name="upload" />{t('importTitle')}</button></div>
    {/if}

    {#if readings.length}
      <section class="panel">
        <div class="head">
          <h2>{t('readings')}</h2>
          <div class="buttons">
            <button onclick={() => (dialog = 'import')}><Icon name="upload" />{t('import')}</button>
            {#each ['csv', 'pdf'] as format (format)}
              <a
                class="button"
                download
                aria-label={t('download', { format: format.toUpperCase() })}
                href="/api/v1/export/readings.{format}?meter_id={id}&lang={locale.lang}"
                ><Icon name="download" />{format.toUpperCase()}</a
              >
            {/each}
          </div>
        </div>
        <table>
          <thead>
            <tr>
              <th>{t('date')}</th>
              <th class="r">{t('value')}</th>
              <th class="r">{t('consumption')}</th>
              {#if priced}<th class="r wide">{t('costs')}</th>{/if}
              <th class="r wide">{t('dailyAverage')}</th>
              <th class="r wide">{t('change')}</th>
              {#if comparable}<th class="r wide">{t('changeToLastYear')}</th>{/if}
              <th></th>
            </tr>
          </thead>
          <tbody>
            {#each readings as r (r.id)}
              <tr class={{ more: r.photos.length > 0 || r.note !== '' || r.new_start !== null }}>
                <td>{day(r.date)}</td>
                <td class="r">{num(r.value, 4)}</td>
                <td class="r">
                  {#if r.period}
                    {#if r.period.high}
                      {const label = $derived(t('moreThanUsual', { pct: above(r.period) }))}
                      <span class="mark" role="img" aria-label={label} title={label}><Icon name="warning" /></span>
                    {/if}
                    <strong>{num(r.period.consumption)}</strong>
                    {#if r.period.cost !== null}<div class="narrow">{money(r.period.cost)}</div>{/if}
                    <div class="narrow"><Change value={r.period.change} pct={null} /></div>
                  {:else}–{/if}
                </td>
                {#if priced}<td class="r wide">{r.period?.cost == null ? '–' : money(r.period.cost)}</td>{/if}
                <td class="r wide">{r.period ? num(r.period.per_day) : '–'}</td>
                <td class="r wide"
                  >{#if r.period}<Change value={r.period.change} pct={r.period.change_pct} />{:else}–{/if}</td
                >
                {#if comparable}
                  <td class="r wide"
                    >{#if r.period}<Change
                        value={r.period.last_year_change}
                        pct={r.period.last_year_change_pct}
                      />{:else}–{/if}</td
                  >
                {/if}
                <td class="r edit">
                  <button class="icon" aria-label="{t('editReading')}, {day(r.date)}" onclick={() => (editing = r)}
                    ><Icon name="edit" /></button
                  >
                </td>
              </tr>
              {#if r.photos.length || r.note || r.new_start !== null}
                <tr>
                  <td colspan="8" class="extra">
                    {#if r.new_start !== null}
                      <p>{t('exchangedShort', { value: `${num(r.new_start, 4)} ${unit}` })}</p>
                    {/if}
                    {#if r.note}<p class="note">{r.note}</p>{/if}
                    {#each r.photos as p (p)}
                      <button
                        class="thumb"
                        aria-label={t('openPhoto', { date: day(r.date) })}
                        onclick={() => (photo = { id: p, date: r.date })}
                        ><img src="/api/v1/photos/{p}?size=thumb" alt="" loading="lazy" /></button
                      >
                    {/each}
                  </td>
                </tr>
              {/if}
            {/each}
          </tbody>
        </table>
      </section>
    {/if}
    <div><button class="danger" onclick={() => (dialog = 'delete')}>{t('deleteMeter')}</button></div>
  </div>

  {#if dialog === 'read'}
    <ReadingForm {meter} onclose={() => (dialog = null)} onsaved={reload} />
  {:else if dialog === 'edit'}
    <MeterForm {meter} onclose={() => (dialog = null)} onsaved={reload} />
  {:else if dialog === 'import'}
    <ImportForm {meter} {readings} onclose={() => (dialog = null)} onsaved={reload} />
  {:else if dialog === 'delete'}
    <Confirm
      title={t('deleteMeter')}
      text={t('deleteMeterText', { name: meter.name })}
      action={t('delete')}
      onclose={() => (dialog = null)}
      onconfirm={async () => {
        await del(`/meters/${id}`)
        go('/')
      }}
    />
  {/if}
  {#if editing}
    {const target = $derived(editing)}
    <ReadingForm
      {meter}
      reading={target}
      onclose={() => (editing = null)}
      onsaved={reload}
      ondelete={() => {
        removing = target
        editing = null
      }}
    />
  {/if}
  {#if removing}
    {const target = $derived(removing)}
    <Confirm
      title={t('deleteReading')}
      text={t('deleteReadingText', { date: day(target.date) })}
      action={t('delete')}
      onclose={() => (removing = null)}
      onconfirm={async () => {
        await del(`/readings/${target.id}`)
        reload()
      }}
    />
  {/if}
  {#if photo}
    <Dialog wide title={day(photo.date)} onclose={() => (photo = null)}>
      <img class="full" src="/api/v1/photos/{photo.id}" alt={t('value')} />
    </Dialog>
  {/if}
{/if}

<style>
  .back {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    min-height: 44px;
    margin: -0.75rem 0 0.25rem -0.375rem;
    color: var(--muted);
    text-decoration: none;
  }
  .buttons {
    display: flex;
    gap: 0.625rem;
  }
  dl {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 1rem;
    margin: 0;
  }
  dl.four {
    grid-template-columns: repeat(4, 1fr);
  }
  .high {
    display: flex;
    gap: 0.75rem;
  }
  .mark {
    color: var(--warn-mark);
  }
  .mark :global(svg) {
    width: 17px;
    height: 17px;
    vertical-align: -3px;
  }
  dt,
  dl p {
    color: var(--muted);
    font-size: 0.875rem;
  }
  dd {
    margin: 0.125rem 0;
    font-size: 1.5rem;
    font-weight: 650;
    letter-spacing: -0.02em;
  }
  dd span {
    color: var(--muted);
    font-size: 0.9375rem;
    font-weight: 500;
    letter-spacing: 0;
  }
  dl .cost {
    color: var(--text);
    font-size: 1rem;
    font-weight: 550;
  }
  .chart-head {
    margin-bottom: 0.75rem;
  }
  table {
    margin-top: 0.5rem;
  }
  .more td {
    border-bottom: 0;
    padding-bottom: 0;
  }
  .extra {
    padding: 0 0 0.75rem;
    color: var(--muted);
    font-size: 0.875rem;
  }
  .note {
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
  .edit {
    width: 44px;
    padding-top: 0;
    padding-bottom: 0;
  }
  .edit button {
    margin-right: -0.625rem;
  }
  .narrow {
    display: none;
    color: var(--muted);
    font-size: 0.8125rem;
  }
  .thumb {
    min-height: 0;
    margin: 0.375rem 0.375rem 0 0;
    padding: 0;
    border: 0;
    border-radius: 8px;
    overflow: hidden;
  }
  .thumb img {
    display: block;
    width: 64px;
    height: 64px;
    object-fit: cover;
  }
  .full {
    display: block;
    max-width: 100%;
    max-height: 75dvh;
    margin: 0 auto;
    border-radius: 8px;
  }
  @media (max-width: 44rem) {
    .wide {
      display: none;
    }
    .narrow {
      display: block;
    }
    dl,
    dl.four {
      grid-template-columns: 1fr 1fr;
    }
    dl:not(.four) > :first-child {
      grid-column: 1 / -1;
    }
    .head > .buttons {
      flex-wrap: wrap;
      width: 100%;
    }
    .head > .buttons > * {
      flex: 1;
    }
    th,
    td {
      padding-left: 0.375rem;
      padding-right: 0.375rem;
    }
  }
</style>

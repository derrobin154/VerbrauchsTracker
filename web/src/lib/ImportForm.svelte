<script lang="ts">
  import { post, type Meter, type Reading } from './api'
  import {
    dateOrder,
    decode,
    findDecimal,
    guess,
    parseCSV,
    parseDate,
    parseValue,
    plainText,
    type Columns,
    type Decimal,
  } from './csv'
  import Dialog from './Dialog.svelte'
  import Icon from './Icon.svelte'
  import { day, errorText, kindName, locale, num, t, today } from './i18n.svelte'

  let {
    meter,
    readings,
    onclose,
    onsaved,
  }: { meter: Meter; readings: Reading[]; onclose: () => void; onsaved: () => void } = $props()

  const shownRows = 200
  const maxRows = 10000

  let name = $state('')
  let table = $state.raw<string[][]>([])
  let header = $state(false)
  let columns = $state<Columns>({ date: -1, value: -1, newStart: -1, note: -1, meter: -1 })
  let decimal = $state<Decimal>(',')
  let only = $state('') // the meter to take from a file with several
  let skipped = $state<Record<number, boolean>>({})
  let over = $state(false)
  let busy = $state(false)
  let error = $state('')
  let result = $state<{ imported: number; skipped: number } | null>(null)

  type Status = 'ok' | 'exists' | 'unreadable' | 'future' | 'duplicate' | 'lower'
  interface Row {
    index: number
    date: string | null
    dateText: string
    value: number | null
    valueText: string
    newStart: number | null
    note: string
    status: Status
  }

  const body = $derived(table.slice(header ? 1 : 0))
  const width = $derived(Math.max(0, ...table.slice(0, 50).map((r) => r.length)))
  const title = (i: number) => (header && table[0][i]) || t('columnNumber', { n: i + 1 })
  const names = $derived(columns.meter < 0 ? [] : [...new Set(body.map((r) => plainText(r[columns.meter] ?? '')))].filter(Boolean))

  const rows = $derived.by((): Row[] => {
    if (columns.date < 0 || columns.value < 0) return []
    const cell = (r: string[], i: number) => (i < 0 ? '' : (r[i] ?? ''))
    const order = dateOrder(body.map((r) => cell(r, columns.date)))
    const taken = new Set(readings.map((r) => r.date))
    const seen = new Set<string>()
    const out = body
      .map((r, index) => ({ r, index }))
      .filter(({ r }) => names.length < 2 || plainText(cell(r, columns.meter)) === only)
      .map(({ r, index }): Row => {
        const dateText = cell(r, columns.date)
        const valueText = cell(r, columns.value)
        const startText = cell(r, columns.newStart)
        const row: Row = {
          index,
          dateText,
          valueText,
          date: parseDate(dateText, order),
          value: parseValue(valueText, decimal),
          newStart: startText ? parseValue(startText, decimal) : null,
          note: plainText(cell(r, columns.note)).slice(0, 1000),
          status: 'ok',
        }
        if (row.date === null || row.value === null || (startText && row.newStart === null)) row.status = 'unreadable'
        else if (row.date > today()) row.status = 'future'
        else if (taken.has(row.date)) row.status = 'exists'
        else if (seen.has(row.date) && !skipped[index]) row.status = 'duplicate'
        else if (!skipped[index]) seen.add(row.date)
        return row
      })
    // Look for a falling meter among the stored readings and the chosen rows.
    const all = [
      ...readings.map((r) => ({ date: r.date, value: r.value, base: r.new_start ?? r.value, row: null as Row | null })),
      ...out
        .filter((r) => r.status === 'ok' && !skipped[r.index])
        .map((r) => ({ date: r.date!, value: r.value!, base: r.newStart ?? r.value!, row: r as Row | null })),
    ].sort((a, b) => (a.date < b.date ? -1 : 1))
    for (let i = 1; i < all.length; i++) {
      const row = all[i].row ?? all[i - 1].row
      if (row && all[i].value < all[i - 1].base) row.status = 'lower'
    }
    const rank = (r: Row) => (r.status === 'lower' ? 0 : r.status === 'unreadable' ? 1 : r.status === 'ok' ? 2 : 3)
    return out.sort((a, b) => rank(a) - rank(b) || ((a.date ?? '') < (b.date ?? '') ? -1 : 1))
  })

  const usable = (r: Row) => r.status === 'ok' || r.status === 'lower'
  const chosen = $derived(rows.filter((r) => usable(r) && !skipped[r.index]))
  const falling = $derived(chosen.filter((r) => r.status === 'lower').length)
  const count = (status: Status) => rows.filter((r) => r.status === status).length
  const notes = $derived(
    [
      count('exists') && t('importExists', { n: count('exists') }),
      count('duplicate') && t('importDuplicate', { n: count('duplicate') }),
      count('unreadable') && t('importUnreadable', { n: count('unreadable') }),
      count('future') && t('importFuture', { n: count('future') }),
    ].filter(Boolean),
  )

  async function read(file: File | undefined) {
    if (!file) return
    error = ''
    table = []
    if (file.size > 5_000_000) {
      error = t('importTooLarge')
      return
    }
    const data = await file.arrayBuffer().catch(() => null)
    if (!data) {
      error = t('importNoData')
      return
    }
    // Excel workbooks are zip files or, in the old format, OLE files.
    const magic = [...new Uint8Array(data, 0, Math.min(2, data.byteLength))].join()
    if (magic === '80,75' || magic === '208,207') {
      error = t('importExcel')
      return
    }
    const parsed = parseCSV(decode(data))
    const found = guess(parsed.rows, [meter.name, meter.serial, kindName(meter.kind)])
    if (parsed.rows.length === 0 || found.columns.date < 0 || found.columns.value < 0) {
      error = t('importNoData')
      return
    }
    name = file.name
    header = found.header
    columns = found.columns
    skipped = {}
    table = parsed.rows
    detectDecimal(parsed.separator)
    only = names.includes(meter.name) ? meter.name : (names[0] ?? '')
  }

  function detectDecimal(separator?: string) {
    const cells = body.map((r) => r[columns.value] ?? '')
    decimal = findDecimal(cells) ?? (separator === ',' ? '.' : locale.lang === 'de' ? ',' : '.')
  }

  function drop(e: DragEvent) {
    e.preventDefault()
    over = false
    read(e.dataTransfer?.files[0])
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    error = ''
    if (chosen.length > maxRows) {
      error = t('importTooLarge')
      return
    }
    busy = true
    try {
      result = await post(`/meters/${meter.id}/readings/import`, {
        readings: chosen.map((r) => ({ date: r.date, value: r.value, new_start: r.newStart, note: r.note })),
        confirm: falling > 0,
      })
    } catch (e) {
      error = errorText(e)
    }
    busy = false
  }
</script>

{#snippet column(key: keyof Columns, label: string)}
  <label
    >{label}<select
      bind:value={columns[key]}
      onchange={() => {
        skipped = {}
        if (key === 'value') detectDecimal()
      }}
    >
      {#each { length: width }, i (i)}<option value={i}>{title(i)}</option>{/each}
    </select></label
  >
{/snippet}

<Dialog title={t('importTitle')} onclose={result ? onsaved : onclose}>
  {#if result}
    <div class="done" role="status">
      <p><strong>{result.imported === 1 ? t('importedOne') : t('imported', { n: num(result.imported) })}</strong></p>
      <div class="actions"><button class="primary" onclick={onsaved}>{t('close')}</button></div>
    </div>
  {:else}
    <form onsubmit={submit}>
      <p class="muted meter">{meter.name}{meter.location ? `, ${meter.location}` : ''}</p>
      <label
        class={['file', { over, chosen: table.length }]}
        ondragover={(e) => {
          e.preventDefault()
          over = true
        }}
        ondragleave={() => (over = false)}
        ondrop={drop}
      >
        <Icon name="upload" />
        <span
          >{table.length ? name : t('chooseFile')}<small>{table.length ? t('otherFile') : t('chooseFileHint')}</small></span
        >
        <input
          type="file"
          accept=".csv,.txt,.tsv,text/csv,text/plain"
          onchange={(e) => {
            read(e.currentTarget.files?.[0])
            e.currentTarget.value = ''
          }}
        />
      </label>
      {#if table.length}
        <div class="columns">
          {@render column('date', t('columnDate'))}
          {@render column('value', t('columnValue'))}
          <label
            >{t('decimal')}<select bind:value={decimal}>
              <option value=",">{t('decimalComma')}</option>
              <option value=".">{t('decimalPoint')}</option>
            </select></label
          >
        </div>
        {#if names.length > 1}
          <label
            >{t('importMeter')}<select bind:value={only} onchange={() => (skipped = {})}>
              {#each names as n (n)}<option value={n}>{n}</option>{/each}
            </select></label
          >
        {/if}
        {#if falling}
          <p class="warning" role="alert">{falling === 1 ? t('importLowerOne') : t('importLower', { n: falling })}</p>
        {/if}
        <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
        <div class="preview" tabindex="0" role="region" aria-label={t('importPreview')}>
          <table>
            <thead>
              <tr><th></th><th>{t('date')}</th><th class="r">{t('value')}</th><th></th></tr>
            </thead>
            <tbody>
              {#each rows.slice(0, shownRows) as r (r.index)}
                <tr class={{ off: !usable(r) || skipped[r.index], lower: r.status === 'lower' }}>
                  <td class="tick">
                    <input
                      type="checkbox"
                      aria-label={t('importRow', { date: r.date ? day(r.date) : r.dateText })}
                      checked={usable(r) && !skipped[r.index]}
                      disabled={!usable(r)}
                      onchange={(e) => (skipped[r.index] = !e.currentTarget.checked)}
                    />
                  </td>
                  <td class="date">{r.date ? day(r.date) : r.dateText || '–'}</td>
                  <td class="r">{r.value === null ? r.valueText || '–' : num(r.value, 4)}</td>
                  <td class="state">
                    {#if skipped[r.index]}{t('rowSkipped')}
                    {:else if r.status === 'lower'}{t('rowLower')}
                    {:else if r.status === 'exists'}{t('rowExists')}
                    {:else if r.status === 'duplicate'}{t('rowDuplicate')}
                    {:else if r.status === 'unreadable'}{t('rowUnreadable')}
                    {:else if r.status === 'future'}{t('rowFuture')}
                    {:else if r.newStart !== null}{t('exchangedShort', { value: num(r.newStart, 4) })}
                    {:else}{r.note}{/if}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        {#if rows.length > shownRows || notes.length}
          <p class="hint">
            {#if rows.length > shownRows}{t('importMore', { n: num(rows.length - shownRows) })}{/if}
            {notes.join(' ')}
          </p>
        {/if}
      {/if}
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="actions">
        <button type="button" onclick={onclose}>{t('cancel')}</button>
        <button class="primary" disabled={busy || chosen.length === 0}
          >{chosen.length === 0
            ? t('import')
            : falling
              ? t('importAnyway', { n: num(chosen.length) })
              : chosen.length === 1
                ? t('importOne')
                : t('importMany', { n: num(chosen.length) })}</button
        >
      </div>
    </form>
  {/if}
</Dialog>

<style>
  .meter {
    margin: -0.25rem 0 0;
  }
  .file {
    position: relative;
    display: flex;
    align-items: center;
    gap: 0.875rem;
    padding: 1.25rem 1rem;
    border: 1px dashed var(--line-strong);
    border-radius: 10px;
    overflow-wrap: anywhere;
    cursor: pointer;
  }
  .file.chosen {
    padding: 0.625rem 1rem;
  }
  .file.over {
    border-color: var(--accent);
    background: var(--accent-soft);
  }
  .file:focus-within {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .file :global(svg) {
    color: var(--muted);
  }
  .file small {
    display: block;
  }
  .file input {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
  }
  .columns {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 0.75rem;
  }
  .preview {
    max-height: 17rem;
    overflow: auto;
    border: 1px solid var(--line);
    border-radius: 10px;
  }
  thead th {
    position: sticky;
    top: 0;
    background: var(--surface);
  }
  th,
  td {
    padding-top: 0.375rem;
    padding-bottom: 0.375rem;
  }
  .tick {
    width: 44px;
    padding-left: 0.75rem;
  }
  .tick input {
    display: block;
    width: 18px;
    height: 18px;
    min-height: 0;
    margin: 0;
    accent-color: var(--accent);
  }
  .date {
    white-space: nowrap;
  }
  .state {
    max-width: 11rem;
    padding-right: 0.75rem;
    color: var(--muted);
    font-size: 0.8125rem;
    overflow-wrap: break-word;
  }
  .off td {
    color: var(--muted);
  }
  .lower td {
    background: var(--warn-bg);
    color: var(--warn-text);
  }
  .hint {
    margin: -0.5rem 0 0;
    color: var(--muted);
    font-size: 0.875rem;
  }
  @media (max-width: 40rem) {
    .columns {
      grid-template-columns: 1fr 1fr;
    }
    .columns > :last-child {
      grid-column: 1 / -1;
    }
  }
</style>

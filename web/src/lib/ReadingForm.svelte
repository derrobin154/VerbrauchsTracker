<script lang="ts">
  import { onDestroy } from 'svelte'
  import { ApiError, del, post, put, uploadPhoto, type Meter, type Reading } from './api'
  import Dialog from './Dialog.svelte'
  import Icon from './Icon.svelte'
  import { day, errorText, inputNumber, num, parseNumber, t, today } from './i18n.svelte'

  let {
    meter,
    reading,
    onclose,
    onsaved,
    ondelete,
  }: {
    meter: Meter
    reading?: Reading
    onclose: () => void
    onsaved: () => void
    ondelete?: () => void
  } = $props()

  // The form edits a copy, so later changes of the properties do not matter.
  // svelte-ignore state_referenced_locally
  const start = reading
  let id = $state(start?.id)
  let date = $state(start?.date ?? today())
  let value = $state(start ? inputNumber(start.value) : '')
  let exchanged = $state(start?.new_start != null)
  let newStart = $state(start?.new_start != null ? inputNumber(start.new_start) : '0')
  let note = $state(start?.note ?? '')
  let photos = $state(start?.photos ?? [])
  let pending = $state<{ file: File; url: string }[]>([])
  let busy = $state(false)
  let error = $state('')
  let warning = $state('')
  let changed = false

  const parsed = $derived(parseNumber(value))
  const last = $derived(start ? null : meter.last_reading)
  const consumption = $derived(last && parsed !== null && date > last.date ? parsed - last.base : null)

  onDestroy(() => pending.forEach((p) => URL.revokeObjectURL(p.url)))

  function choose(e: Event) {
    const input = e.currentTarget as HTMLInputElement
    for (const file of input.files ?? []) pending.push({ file, url: URL.createObjectURL(file) })
    input.value = ''
  }

  function drop(i: number) {
    URL.revokeObjectURL(pending[i].url)
    pending.splice(i, 1)
  }

  async function removeStored(photo: number) {
    error = ''
    try {
      await del(`/photos/${photo}`)
      photos = photos.filter((p) => p !== photo)
      changed = true
    } catch (e) {
      error = errorText(e)
    }
  }

  // Deleted photos and a saved reading must show up even after a cancel.
  const close = () => (changed ? onsaved() : onclose())

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    error = ''
    const first = exchanged ? parseNumber(newStart) : null
    if (parsed === null || (exchanged && first === null)) {
      error = t('badNumber')
      return
    }
    busy = true
    try {
      const body = { date, value: parsed, new_start: first, note, confirm: warning !== '', warn_high: true }
      const saved = id
        ? await put<Reading>(`/readings/${id}`, body)
        : await post<Reading>(`/meters/${meter.id}/readings`, body)
      id = saved.id
      changed = true
    } catch (e) {
      busy = false
      if (e instanceof ApiError && e.code === 'lower_than_previous') warning = t('lowerThanPrevious')
      else if (e instanceof ApiError && e.code === 'higher_than_next') warning = t('higherThanNext')
      else if (e instanceof ApiError && e.code === 'high_consumption' && e.details) {
        const { consumption, usual } = e.details
        warning = t('highConsumption', {
          value: `${num(consumption)} ${meter.unit}`,
          pct: num((consumption / usual - 1) * 100, 0),
        })
      } else error = errorText(e)
      return
    }
    try {
      while (pending.length) {
        photos.push((await uploadPhoto(id, pending[0].file)).id)
        drop(0)
      }
      onsaved()
    } catch (e) {
      error = t('photoFailed', { error: errorText(e) })
    }
    busy = false
  }

  const edited = () => (warning = '')
</script>

<Dialog title={start ? t('editReading') : t('newReading')} onclose={close}>
  <form onsubmit={submit}>
    <p class="muted meter">{meter.name}{meter.location ? `, ${meter.location}` : ''}</p>
    <label>{t('date')}<input type="date" bind:value={date} max={today()} required oninput={edited} /></label>
    <label>
      {exchanged ? t('oldValue') : t('value')}
      <span class="unit">
        <!-- svelte-ignore a11y_autofocus -->
        <input
          class="value"
          bind:value
          inputmode="decimal"
          autocomplete="off"
          required
          autofocus={!start}
          oninput={edited}
        />
        <span>{meter.unit}</span>
      </span>
    </label>
    {#if last}
      <p class="hint" aria-live="polite">
        {t('previous', { value: `${num(last.base, 4)} ${meter.unit}`, date: day(last.date) })}
        {#if consumption !== null && consumption >= 0}
          <br /><strong>{t('preview', { value: `${num(consumption, 4)} ${meter.unit}` })}</strong>
        {/if}
      </p>
    {/if}
    {#if warning}<p class="warning" role="alert">{warning}</p>{/if}
    <label class="check"
      ><input type="checkbox" bind:checked={exchanged} onchange={edited} /><span>{t('exchanged')}</span></label
    >
    {#if exchanged}
      <label>
        {t('newStart')}
        <span class="unit">
          <input class="value" bind:value={newStart} inputmode="decimal" autocomplete="off" required oninput={edited} />
          <span>{meter.unit}</span>
        </span>
      </label>
    {/if}
    <div class="photos" role="group" aria-label={t('photos')}>
      {#each photos as photo (photo)}
        <div class="photo">
          <img src="/api/v1/photos/{photo}?size=thumb" alt="" />
          <button type="button" aria-label={t('removePhoto')} onclick={() => removeStored(photo)}
            ><Icon name="close" /></button
          >
        </div>
      {/each}
      {#each pending as p, i (p.url)}
        <div class="photo">
          <img src={p.url} alt="" />
          <button type="button" aria-label={t('removePhoto')} disabled={busy} onclick={() => drop(i)}
            ><Icon name="close" /></button
          >
        </div>
      {/each}
      <label class="add"
        ><Icon name="camera" />{t('addPhoto')}<input type="file" accept="image/*" multiple onchange={choose} /></label
      >
    </div>
    <label
      ><span>{t('note')} <small>{t('optional')}</small></span><textarea bind:value={note} rows="2" maxlength="1000"
      ></textarea></label
    >
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="actions">
      {#if ondelete}<button type="button" class="danger" onclick={ondelete}>{t('delete')}</button>{/if}
      <button type="button" onclick={close}>{t('cancel')}</button>
      <button class="primary" disabled={busy}>{warning ? t('saveAnyway') : t('save')}</button>
    </div>
  </form>
</Dialog>

<style>
  .meter {
    margin: -0.25rem 0 0;
  }
  .value {
    font-size: 1.375rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .hint {
    margin: -0.5rem 0 0;
    color: var(--muted);
    font-size: 0.875rem;
  }
  .hint strong {
    color: var(--text);
  }
  .photos {
    display: flex;
    flex-wrap: wrap;
    gap: 0.625rem;
  }
  .photo {
    position: relative;
  }
  .photo img {
    display: block;
    width: 84px;
    height: 84px;
    object-fit: cover;
    border-radius: 10px;
    background: var(--sunken);
  }
  .photo button {
    position: absolute;
    top: -8px;
    right: -8px;
    width: 30px;
    min-height: 30px;
    padding: 0;
    border-radius: 50%;
  }
  .photo button :global(svg) {
    width: 15px;
    height: 15px;
  }
  .add {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.25rem;
    min-width: 84px;
    height: 84px;
    padding: 0 0.75rem;
    border: 1px dashed var(--line-strong);
    border-radius: 10px;
    color: var(--muted);
    font-size: 0.8125rem;
    cursor: pointer;
  }
  .add:focus-within {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .add input {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
  }
</style>

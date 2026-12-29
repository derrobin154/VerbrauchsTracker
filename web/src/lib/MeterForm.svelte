<script lang="ts">
  import { post, put, type Interval, type Meter, type MeterInput } from './api'
  import ColorPicker from './ColorPicker.svelte'
  import Dialog from './Dialog.svelte'
  import { errorText, t } from './i18n.svelte'

  let { meter, onclose, onsaved }: { meter?: Meter; onclose: () => void; onsaved: (m: Meter) => void } = $props()

  const kinds = ['electricity', 'gas', 'water', 'heat'] as const
  const units: Record<string, string> = { electricity: 'kWh', gas: 'm³', water: 'm³', heat: 'kWh' }
  const intervals: Interval[] = ['weekly', 'monthly', 'quarterly', 'yearly']
  const known = (kind: string) => (kinds as readonly string[]).includes(kind)

  // The form edits a copy, so later changes of the property do not matter.
  // svelte-ignore state_referenced_locally
  const start = meter
  let kind = $state(start ? (known(start.kind) ? start.kind : 'custom') : 'electricity')
  let customKind = $state(start && !known(start.kind) ? start.kind : '')
  let form = $state<MeterInput>({
    name: start?.name ?? '',
    kind: '',
    unit: start?.unit ?? 'kWh',
    serial: start?.serial ?? '',
    location: start?.location ?? '',
    interval: start?.interval ?? 'monthly',
    color: start?.color ?? '',
    warn_pct: start?.warn_pct ?? 50,
    archived: start?.archived ?? false,
  })
  // Keeps a value that was set through the API.
  const levels = [...new Set([25, 50, 100, form.warn_pct])].filter((n) => n > 0).sort((a, b) => a - b)
  let busy = $state(false)
  let error = $state('')

  function kindChanged() {
    // Only replace a unit that was suggested, not one that was typed.
    if (units[kind] && (form.unit === '' || Object.values(units).includes(form.unit))) form.unit = units[kind]
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    error = ''
    const body = { ...form, kind: kind === 'custom' ? customKind : kind }
    try {
      onsaved(start ? await put<Meter>(`/meters/${start.id}`, body) : await post<Meter>('/meters', body))
    } catch (e) {
      error = errorText(e)
    }
    busy = false
  }
</script>

<Dialog title={start ? t('editMeter') : t('addMeter')} {onclose}>
  <form onsubmit={submit}>
    <label>{t('name')}<input bind:value={form.name} required maxlength="100" /></label>
    <div class="pair">
      <label
        >{t('kind')}<select bind:value={kind} onchange={kindChanged}>
          {#each kinds as k (k)}<option value={k}>{t(k)}</option>{/each}
          <option value="custom">{t('customKind')}</option>
        </select></label
      >
      <label>{t('unit')}<input bind:value={form.unit} required maxlength="20" autocapitalize="off" /></label>
    </div>
    {#if kind === 'custom'}
      <label>{t('customKindName')}<input bind:value={customKind} required maxlength="50" /></label>
    {/if}
    <label
      >{t('interval')}<select bind:value={form.interval}>
        {#each intervals as i (i)}<option value={i}>{t(i)}</option>{/each}
      </select></label
    >
    <label
      >{t('warnHigh')}<select bind:value={form.warn_pct}>
        <option value={0}>{t('warnNever')}</option>
        {#each levels as n (n)}<option value={n}>{t('warnAbove', { n })}</option>{/each}
      </select>
      {#if form.warn_pct > 0}<small>{t(kind === 'gas' || kind === 'heat' ? 'warnHintSeasonal' : 'warnHint')}</small
        >{/if}</label
    >
    <div class="pair">
      <label
        ><span>{t('serial')} <small>{t('optional')}</small></span><input bind:value={form.serial} maxlength="100" /></label
      >
      <label
        ><span>{t('location')} <small>{t('optional')}</small></span><input
          bind:value={form.location}
          maxlength="100"
        /></label
      >
    </div>
    <ColorPicker bind:value={form.color} />
    {#if start}
      <label class="check"
        ><input type="checkbox" bind:checked={form.archived} /><span
          >{t('archived')}<small>{t('archivedHint')}</small></span
        ></label
      >
    {/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="actions">
      <button type="button" onclick={onclose}>{t('cancel')}</button>
      <button class="primary" disabled={busy}>{t('save')}</button>
    </div>
  </form>
</Dialog>

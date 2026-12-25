<script lang="ts">
  import { del, get, post, type ApiKey } from '../../lib/api'
  import Confirm from '../../lib/Confirm.svelte'
  import Dialog from '../../lib/Dialog.svelte'
  import Icon from '../../lib/Icon.svelte'
  import { day, errorText, t } from '../../lib/i18n.svelte'

  let keys = $state<ApiKey[] | null>(null)
  let error = $state('')
  let adding = $state(false)
  let created = $state<ApiKey | null>(null)
  let revoking = $state<ApiKey | null>(null)
  let copied = $state(false)
  let busy = $state(false)
  let formError = $state('')
  let form = $state({ name: '', scope: 'read', days: '365' })

  async function load() {
    try {
      keys = await get<ApiKey[]>('/api-keys')
    } catch (e) {
      error = errorText(e)
    }
  }
  load()

  function add() {
    form = { name: '', scope: 'read', days: '365' }
    formError = ''
    adding = true
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    formError = ''
    try {
      created = await post<ApiKey>('/api-keys', {
        name: form.name,
        scope: form.scope,
        expires_in_days: Number(form.days),
      })
      adding = copied = false
      load()
    } catch (e) {
      formError = errorText(e)
    }
    busy = false
  }

  let field = $state<HTMLInputElement>()

  async function copy() {
    // The clipboard API needs HTTPS, selecting the text works everywhere.
    field?.select()
    try {
      await navigator.clipboard.writeText(created?.key ?? '')
      copied = true
    } catch {
      copied = document.execCommand('copy')
    }
  }

  function describe(k: ApiKey) {
    return [
      t(k.scope === 'write' ? 'scopeWrite' : 'scopeRead'),
      k.expires_at && (new Date(k.expires_at) < new Date() ? t('expired') : t('expiresOn', { date: day(k.expires_at) })),
      k.last_used_at ? t('lastUsed', { date: day(k.last_used_at) }) : t('neverUsed'),
    ]
      .filter(Boolean)
      .join(', ')
  }
</script>

<section class="panel stack">
  <div class="head">
    <h2>{t('apiKeys')}</h2>
    <button onclick={add}><Icon name="plus" />{t('addKey')}</button>
  </div>
  <p class="muted">{t('apiText')} <a href="/api/v1/openapi.yaml">{t('apiDocs')}</a></p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if keys?.length === 0}<p>{t('noKeys')}</p>{/if}
  {#if keys?.length}
    <ul class="list">
      {#each keys as k (k.id)}
        <li>
          <div>
            <h3>{k.name} <small>{k.prefix}…</small></h3>
            <small>{describe(k)}</small>
          </div>
          <button onclick={() => (revoking = k)}>{t('revoke')}</button>
        </li>
      {/each}
    </ul>
  {/if}
</section>

{#if adding}
  <Dialog title={t('addKey')} onclose={() => (adding = false)}>
    <form onsubmit={submit}>
      <label>{t('name')}<input bind:value={form.name} required maxlength="100" /></label>
      <label
        >{t('scope')}<select bind:value={form.scope}>
          <option value="read">{t('scopeRead')}</option>
          <option value="write">{t('scopeWrite')}</option>
        </select></label
      >
      <label
        >{t('expires')}<select bind:value={form.days}>
          <option value="30">{t('expires30')}</option>
          <option value="90">{t('expires90')}</option>
          <option value="365">{t('expires365')}</option>
          <option value="0">{t('expiresNever')}</option>
        </select></label
      >
      {#if formError}<p class="error" role="alert">{formError}</p>{/if}
      <div class="actions">
        <button type="button" onclick={() => (adding = false)}>{t('cancel')}</button>
        <button class="primary" disabled={busy}>{t('addKey')}</button>
      </div>
    </form>
  </Dialog>
{/if}
{#if created}
  <Dialog title={created.name} onclose={() => (created = null)}>
    <div class="stack">
      <p>{t('keyCreated')}</p>
      <input class="key" bind:this={field} readonly value={created.key} aria-label="API-Key" />
      <div class="actions">
        <button onclick={() => (created = null)}>{t('close')}</button>
        <button class="primary" onclick={copy}>{copied ? t('copied') : t('copy')}</button>
      </div>
    </div>
  </Dialog>
{/if}
{#if revoking}
  {const target = $derived(revoking)}
  <Confirm
    title={t('revoke')}
    text={t('revokeText', { name: target.name })}
    action={t('revoke')}
    onclose={() => (revoking = null)}
    onconfirm={async () => {
      await del(`/api-keys/${target.id}`)
      revoking = null
      load()
    }}
  />
{/if}

<style>
  .key {
    font-family: ui-monospace, Menlo, Consolas, monospace;
  }
</style>

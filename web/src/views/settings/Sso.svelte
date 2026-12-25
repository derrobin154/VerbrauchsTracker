<script lang="ts">
  import { get, put, type SSOSettings } from '../../lib/api'
  import { errorText, t } from '../../lib/i18n.svelte'
  import { app } from '../../lib/state.svelte'

  let form = $state<SSOSettings | null>(null)
  let secret = $state('')
  let error = $state('')
  let done = $state(false)
  let busy = $state(false)

  async function load() {
    try {
      form = await get<SSOSettings>('/settings/sso')
    } catch (e) {
      error = errorText(e)
    }
  }
  load()

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    if (!form) return
    busy = true
    error = ''
    done = false
    try {
      const { enabled, label, issuer, client_id, auto_create, trust_email } = form
      form = await put<SSOSettings>('/settings/sso', {
        enabled,
        label,
        issuer,
        client_id,
        client_secret: secret,
        auto_create,
        trust_email,
      })
      if (app.status) app.status.sso = { enabled: form.enabled, label: form.label }
      secret = ''
      done = true
    } catch (e) {
      error = errorText(e)
    }
    busy = false
  }
</script>

<section class="panel stack">
  <h2>{t('sso')}</h2>
  <p class="muted">{t('ssoText')}</p>
  {#if form}
    <form onsubmit={submit}>
      <label class="check"><input type="checkbox" bind:checked={form.enabled} /><span>{t('ssoEnabled')}</span></label>
      <label
        >{t('callback')}<input readonly value={form.callback_url} onfocus={(e) => e.currentTarget.select()} /><small
          >{t('callbackHint')}</small
        ></label
      >
      <label
        >{t('issuer')}<input
          type="url"
          bind:value={form.issuer}
          required={form.enabled}
          placeholder="https://auth.example.org/"
        /></label
      >
      <label
        >{t('clientId')}<input
          bind:value={form.client_id}
          required={form.enabled}
          autocomplete="off"
          autocapitalize="off"
        /></label
      >
      <label
        >{t('clientSecret')}<input type="password" bind:value={secret} autocomplete="off" />{#if form.has_secret}<small
            >{t('secretKeep')}</small
          >{/if}</label
      >
      <label>{t('ssoLabel')}<input bind:value={form.label} maxlength="40" placeholder="SSO" /></label>
      <label class="check"
        ><input type="checkbox" bind:checked={form.auto_create} /><span
          >{t('autoCreate')}<small>{t('autoCreateHint')}</small></span
        ></label
      >
      <label class="check"
        ><input type="checkbox" bind:checked={form.trust_email} /><span
          >{t('trustEmail')}<small>{t('trustEmailHint')}</small></span
        ></label
      >
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="actions">
        {#if done}<span class="done" role="status">{t('saved')}</span>{/if}
        <button class="primary" disabled={busy}>{t('save')}</button>
      </div>
    </form>
  {:else if error}
    <p class="error" role="alert">{error}</p>
  {/if}
</section>

<style>
  .done {
    align-self: center;
    color: var(--muted);
  }
</style>

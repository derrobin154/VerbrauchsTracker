<script lang="ts">
  import { get, put, type MQTTSettings } from '../../lib/api'
  import { errorText, locale, t } from '../../lib/i18n.svelte'

  let form = $state<MQTTSettings | null>(null)
  let password = $state('')
  let error = $state('')
  let done = $state(false)
  let busy = $state(false)
  // What the server uses, as opposed to what is typed in the form.
  let active = $state(false)

  function show(settings: MQTTSettings) {
    form = settings
    active = settings.enabled
  }

  async function load() {
    try {
      show(await get<MQTTSettings>('/settings/mqtt'))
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
      const { enabled, host, port, tls, username } = form
      show(await put<MQTTSettings>('/settings/mqtt', { enabled, host, port, tls, username, password, lang: locale.lang }))
      password = ''
      done = true
    } catch (e) {
      error = errorText(e)
    }
    busy = false
  }
</script>

<section class="panel stack">
  <h2>{t('homeAssistant')}</h2>
  <p class="muted">{t('mqttText')}</p>
  {#if form}
    {#if active}
      <p class={['status', { off: !form.connected }]}>{t(form.connected ? 'connected' : 'notConnected')}</p>
    {/if}
    <form onsubmit={submit}>
      <label class="check"
        ><input type="checkbox" bind:checked={form.enabled} /><span
          >{t('mqttEnabled')}{#if active}<small>{t('mqttDisableHint')}</small>{/if}</span
        ></label
      >
      <label
        >{t('mqttHost')}<input
          bind:value={form.host}
          required={form.enabled}
          maxlength="255"
          placeholder="192.168.1.10"
          autocomplete="off"
          autocapitalize="off"
          spellcheck="false"
        /><small>{t('mqttHostHint')}</small></label
      >
      <label>{t('port')}<input type="number" bind:value={form.port} required min="1" max="65535" /></label>
      <label class="check"><input type="checkbox" bind:checked={form.tls} /><span>{t('mqttTls')}</span></label>
      <label
        >{t('username')}<input bind:value={form.username} maxlength="200" autocomplete="off" autocapitalize="off" /></label
      >
      <label
        >{t('password')}<input type="password" bind:value={password} autocomplete="new-password" />{#if form.has_password}<small
            >{t('passwordKeep')}</small
          >{/if}</label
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
  .status::before {
    content: '';
    display: inline-block;
    width: 0.625rem;
    height: 0.625rem;
    margin-right: 0.5rem;
    border-radius: 50%;
    background: var(--accent);
  }
  .status.off::before {
    background: var(--danger);
  }
  .done {
    align-self: center;
    color: var(--muted);
  }
</style>

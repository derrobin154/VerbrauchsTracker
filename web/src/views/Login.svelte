<script lang="ts">
  import { post, type User } from '../lib/api'
  import { errorCodeText, errorText, locale, setLang, t } from '../lib/i18n.svelte'
  import { app, go, route } from '../lib/state.svelte'

  const setup = $derived(app.status?.setup_required ?? false)
  const ssoError = $derived(new URLSearchParams(route.path.split('?')[1]).get('error'))

  let username = $state('')
  let password = $state('')
  let busy = $state(false)
  let error = $state('')

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    error = ''
    try {
      const user = await post<User>(setup ? '/setup' : '/auth/login', { username, password })
      if (app.status) app.status.setup_required = false
      if (ssoError) go('/')
      app.user = user
    } catch (e) {
      error = errorText(e)
    }
    busy = false
  }
</script>

<main>
  <img src="/icon.svg" alt="" width="64" height="64" />
  <h1>VerbrauchsTracker</h1>
  <div class="panel">
    {#if setup}
      <h2>{t('setupTitle')}</h2>
      <p class="muted">{t('setupText')}</p>
    {/if}
    {#if ssoError && !error}<p class="error" role="alert">{errorCodeText(ssoError)}</p>{/if}
    <form onsubmit={submit}>
      <label
        >{t('username')}<input
          bind:value={username}
          required
          autocomplete="username"
          autocapitalize="off"
          spellcheck="false"
        /></label
      >
      <label
        >{t('password')}<input
          type="password"
          bind:value={password}
          required
          minlength={setup ? 10 : undefined}
          autocomplete={setup ? 'new-password' : 'current-password'}
        />{#if setup}<small>{t('passwordHint')}</small>{/if}</label
      >
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <button class="primary" disabled={busy}>{setup ? t('setupButton') : t('signIn')}</button>
    </form>
    {#if app.status?.sso.enabled && !setup}
      <p class="or">{t('or')}</p>
      <a class="button" href="/api/v1/auth/sso/start">{t('signInWith', { name: app.status.sso.label || 'SSO' })}</a>
    {/if}
  </div>
  <button class="language" onclick={() => setLang(locale.lang === 'de' ? 'en' : 'de')}>
    {locale.lang === 'de' ? 'English' : 'Deutsch'}
  </button>
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 100dvh;
    padding: 2rem 1.25rem;
  }
  img {
    border-radius: 15px;
  }
  h1 {
    margin: 1rem 0 1.5rem;
  }
  .panel {
    display: grid;
    gap: 1rem;
    width: min(24rem, 100%);
  }
  .or {
    color: var(--muted);
    text-align: center;
  }
  .language {
    margin-top: 1rem;
    border-color: transparent;
    background: none;
    color: var(--muted);
  }
</style>

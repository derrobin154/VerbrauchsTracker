<script lang="ts">
  import { post, put, type User } from '../../lib/api'
  import { errorText, locale, setLang, t } from '../../lib/i18n.svelte'
  import { app, setTheme, theme, type Theme } from '../../lib/state.svelte'

  let name = $state(app.user?.display_name ?? '')
  let nameState = $state({ busy: false, error: '', done: false })
  let current = $state('')
  let next = $state('')
  let passwordState = $state({ busy: false, error: '', done: false })
  const themes: Theme[] = ['light', 'dark', 'system']

  async function run(state: { busy: boolean; error: string; done: boolean }, action: () => Promise<void>) {
    Object.assign(state, { busy: true, error: '', done: false })
    try {
      await action()
      state.done = true
    } catch (e) {
      state.error = errorText(e)
    }
    state.busy = false
  }

  function saveName(e: SubmitEvent) {
    e.preventDefault()
    run(nameState, async () => {
      app.user = await put<User>('/me', { display_name: name })
    })
  }

  function savePassword(e: SubmitEvent) {
    e.preventDefault()
    run(passwordState, async () => {
      await post('/me/password', { current, new: next })
      current = next = ''
    })
  }
</script>

<section class="panel stack">
  <h2>{t('appearance')}</h2>
  <div class="row">
    <span>{t('theme')}</span>
    <div class="segments" role="group" aria-label={t('theme')}>
      {#each themes as choice (choice)}
        <button aria-pressed={theme.choice === choice} onclick={() => setTheme(choice)}>{t(choice)}</button>
      {/each}
    </div>
  </div>
  <div class="row">
    <span>{t('language')}</span>
    <div class="segments" role="group" aria-label={t('language')}>
      <button aria-pressed={locale.lang === 'de'} onclick={() => setLang('de')}>Deutsch</button>
      <button aria-pressed={locale.lang === 'en'} onclick={() => setLang('en')}>English</button>
    </div>
  </div>
</section>

<section class="panel stack">
  <h2>{t('account')}</h2>
  <form onsubmit={saveName}>
    <p class="muted">{t('username')}: {app.user?.username}</p>
    <label>{t('displayName')}<input bind:value={name} maxlength="100" autocomplete="name" /></label>
    {#if nameState.error}<p class="error" role="alert">{nameState.error}</p>{/if}
    <div class="actions">
      {#if nameState.done}<span class="done" role="status">{t('saved')}</span>{/if}
      <button disabled={nameState.busy}>{t('save')}</button>
    </div>
  </form>
</section>

<section class="panel stack">
  <h2>{t('changePassword')}</h2>
  {#if app.user?.has_password}
    <form onsubmit={savePassword}>
      <input type="hidden" autocomplete="username" value={app.user.username} />
      <label
        >{t('currentPassword')}<input
          type="password"
          bind:value={current}
          required
          autocomplete="current-password"
        /></label
      >
      <label
        >{t('newPassword')}<input
          type="password"
          bind:value={next}
          required
          minlength="10"
          autocomplete="new-password"
        /><small>{t('passwordHint')}</small></label
      >
      {#if passwordState.error}<p class="error" role="alert">{passwordState.error}</p>{/if}
      {#if passwordState.done}<p role="status">{t('passwordChanged')}</p>{/if}
      <div class="actions"><button disabled={passwordState.busy}>{t('changePassword')}</button></div>
    </form>
  {:else}
    <p class="muted">{t('noPassword')}</p>
  {/if}
</section>

<style>
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem 1rem;
  }
  .done {
    align-self: center;
    color: var(--muted);
  }
</style>

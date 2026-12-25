<script lang="ts">
  import { get, whenSignedOut, type Status, type User } from './lib/api'
  import Icon from './lib/Icon.svelte'
  import { errorText, locale, t } from './lib/i18n.svelte'
  import { app, go, route, toggleTheme } from './lib/state.svelte'
  import Login from './views/Login.svelte'
  import Meter from './views/Meter.svelte'
  import Overview from './views/Overview.svelte'
  import Reports from './views/Reports.svelte'
  import Settings from './views/Settings.svelte'

  let error = $state('')
  let ready = $state(false)

  whenSignedOut(() => (app.user = null))

  async function start() {
    error = ''
    try {
      app.status = await get<Status>('/status')
      if (!app.status.setup_required) app.user = await get<User>('/me').catch(() => null)
      ready = true
    } catch (e) {
      error = errorText(e)
    }
  }
  start()

  $effect(() => {
    document.documentElement.lang = locale.lang
  })
  $effect(() => {
    if (app.user && route.path.startsWith('/login')) go('/')
  })

  const meterId = $derived(Number(route.path.match(/^\/meters\/(\d+)$/)?.[1] ?? 0))
  const section = $derived(
    route.path.startsWith('/reports') ? 'reports' : route.path.startsWith('/settings') ? 'settings' : 'overview',
  )
  const links = [
    { id: 'overview', href: '#/', icon: 'home' },
    { id: 'reports', href: '#/reports', icon: 'chart' },
    { id: 'settings', href: '#/settings', icon: 'settings' },
  ] as const
</script>

{#if error}
  <main class="center">
    <p role="alert">{error}</p>
    <button onclick={start}>{t('retry')}</button>
  </main>
{:else if !ready}
  <main class="center"><p class="muted">{t('loading')}</p></main>
{:else if !app.user}
  <Login />
{:else}
  <header>
    <div class="bar">
      <a class="brand" href="#/"><img src="/icon.svg" alt="" width="30" height="30" />VerbrauchsTracker</a>
      <nav aria-label="VerbrauchsTracker">
        {#each links as link (link.id)}
          <a href={link.href} aria-current={section === link.id ? 'page' : undefined}>
            <Icon name={link.icon} /><span>{t(link.id)}</span>
          </a>
        {/each}
      </nav>
      <button class="icon theme" aria-label={t('switchTheme')} title={t('switchTheme')} onclick={toggleTheme}>
        <span class="sun"><Icon name="sun" /></span><span class="moon"><Icon name="moon" /></span>
      </button>
    </div>
  </header>
  <main>
    {#if meterId}
      {#key meterId}<Meter id={meterId} />{/key}
    {:else if section === 'reports'}
      <Reports />
    {:else if section === 'settings'}
      <Settings />
    {:else}
      <Overview />
    {/if}
  </main>
{/if}

<style>
  main {
    max-width: 68rem;
    margin: 0 auto;
    padding: 1.5rem max(1.25rem, env(safe-area-inset-right)) 3rem max(1.25rem, env(safe-area-inset-left));
  }
  .center {
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 1rem;
    min-height: 80dvh;
  }
  header {
    position: sticky;
    top: 0;
    z-index: 5;
    padding-top: env(safe-area-inset-top);
    border-bottom: 1px solid var(--line);
    background: var(--surface);
  }
  .bar {
    display: flex;
    align-items: center;
    gap: 1.5rem;
    max-width: 68rem;
    height: 60px;
    margin: 0 auto;
    padding: 0 max(1.25rem, env(safe-area-inset-right)) 0 max(1.25rem, env(safe-area-inset-left));
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 0.625rem;
    color: var(--text);
    font-weight: 650;
    letter-spacing: -0.01em;
    text-decoration: none;
  }
  .brand img {
    border-radius: 7px;
  }
  nav {
    display: flex;
    gap: 0.25rem;
    margin-left: auto;
  }
  nav a {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-height: 44px;
    padding: 0 0.875rem;
    border-radius: 10px;
    color: var(--muted);
    font-weight: 550;
    text-decoration: none;
  }
  nav a:hover {
    background: var(--sunken);
  }
  nav a[aria-current] {
    background: var(--accent-soft);
    color: var(--accent);
  }
  .theme {
    margin-right: -0.75rem;
  }
  .theme span {
    display: grid;
  }
  :global([data-theme='dark']) .moon,
  :global([data-theme='light']) .sun {
    display: none;
  }

  @media (max-width: 44rem) {
    main {
      padding-top: 1.25rem;
      padding-bottom: calc(6rem + env(safe-area-inset-bottom));
    }
    .bar {
      height: 54px;
      justify-content: space-between;
    }
    nav {
      position: fixed;
      inset: auto 0 0;
      justify-content: space-around;
      margin: 0;
      padding: 0.375rem 0.5rem calc(0.375rem + env(safe-area-inset-bottom));
      border-top: 1px solid var(--line);
      background: var(--surface);
    }
    nav a {
      flex: 1;
      flex-direction: column;
      justify-content: center;
      gap: 0.125rem;
      min-height: 50px;
      padding: 0;
      font-size: 0.75rem;
    }
    nav a[aria-current] {
      background: none;
    }
  }
</style>

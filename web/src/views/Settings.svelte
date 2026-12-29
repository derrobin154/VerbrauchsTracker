<script lang="ts">
  import { post } from '../lib/api'
  import { t } from '../lib/i18n.svelte'
  import { app, go, route } from '../lib/state.svelte'
  import Account from './settings/Account.svelte'
  import ApiKeys from './settings/ApiKeys.svelte'
  import HomeAssistant from './settings/HomeAssistant.svelte'
  import Sso from './settings/Sso.svelte'
  import Users from './settings/Users.svelte'

  const tabs = $derived([
    { path: '/settings', label: t('account') },
    { path: '/settings/api', label: t('apiKeys') },
    ...(app.user?.role === 'admin'
      ? [
          { path: '/settings/users', label: t('users') },
          { path: '/settings/sso', label: t('sso') },
          { path: '/settings/homeassistant', label: t('homeAssistant') },
        ]
      : []),
  ])
  const current = $derived(tabs.some((tab) => tab.path === route.path) ? route.path : '/settings')

  async function signOut() {
    await post('/auth/logout').catch(() => {})
    app.user = null
    go('/')
  }
</script>

<div class="stack">
  <div class="head">
    <h1>{t('settings')}</h1>
    <button onclick={signOut}>{t('signOut')}</button>
  </div>
  <nav aria-label={t('settings')}>
    {#each tabs as tab (tab.path)}
      <a href="#{tab.path}" aria-current={current === tab.path ? 'page' : undefined}>{tab.label}</a>
    {/each}
  </nav>
  {#if current === '/settings/api'}
    <ApiKeys />
  {:else if current === '/settings/users'}
    <Users />
  {:else if current === '/settings/sso'}
    <Sso />
  {:else if current === '/settings/homeassistant'}
    <HomeAssistant />
  {:else}
    <Account />
  {/if}
  <p class="version">VerbrauchsTracker {app.status?.version}</p>
</div>

<style>
  .stack {
    max-width: 42rem;
    margin: 0 auto;
  }
  nav {
    display: flex;
    gap: 1.5rem;
    overflow-x: auto;
    border-bottom: 1px solid var(--line);
    scrollbar-width: none;
  }
  nav a {
    padding: 0.625rem 0;
    border-bottom: 2px solid transparent;
    color: var(--muted);
    font-weight: 550;
    text-decoration: none;
    white-space: nowrap;
  }
  nav a[aria-current] {
    border-color: var(--accent);
    color: var(--text);
  }
  nav a:focus-visible {
    outline-offset: -2px;
  }
  .version {
    color: var(--muted);
    font-size: 0.8125rem;
    text-align: center;
  }
</style>

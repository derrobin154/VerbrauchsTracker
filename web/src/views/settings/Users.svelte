<script lang="ts">
  import { del, get, post, put, type User } from '../../lib/api'
  import Confirm from '../../lib/Confirm.svelte'
  import Dialog from '../../lib/Dialog.svelte'
  import Icon from '../../lib/Icon.svelte'
  import { errorText, t } from '../../lib/i18n.svelte'
  import { app } from '../../lib/state.svelte'

  let users = $state<User[]>([])
  let error = $state('')
  let formError = $state('')
  let busy = $state(false)
  let editing = $state<User | 'new' | null>(null)
  let removing = $state<User | null>(null)
  let form = $state({ username: '', display_name: '', email: '', role: 'user', active: true, password: '' })

  async function load() {
    try {
      users = await get<User[]>('/users')
    } catch (e) {
      error = errorText(e)
    }
  }
  load()

  function open(u: User | 'new') {
    formError = ''
    form =
      u === 'new'
        ? { username: '', display_name: '', email: '', role: 'user', active: true, password: '' }
        : {
            username: u.username,
            display_name: u.display_name,
            email: u.email,
            role: u.role,
            active: u.active,
            password: '',
          }
    editing = u
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    if (!editing) return
    busy = true
    formError = ''
    try {
      const saved = editing === 'new' ? await post<User>('/users', form) : await put<User>(`/users/${editing.id}`, form)
      if (saved.id === app.user?.id) app.user = saved
      editing = null
      load()
    } catch (e) {
      formError = errorText(e)
    }
    busy = false
  }

  function describe(u: User) {
    return [
      u.display_name && u.username,
      t(u.role),
      u.id === app.user?.id && t('you'),
      u.sso_linked && 'SSO',
      !u.active && t('inactive'),
    ]
      .filter(Boolean)
      .join(', ')
  }
</script>

<section class="panel stack">
  <div class="head">
    <h2>{t('users')}</h2>
    <button onclick={() => open('new')}><Icon name="plus" />{t('addUser')}</button>
  </div>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <ul class="list">
    {#each users as u (u.id)}
      <li>
        <div>
          <h3>{u.display_name || u.username}</h3>
          <small>{describe(u)}</small>
        </div>
        <button onclick={() => open(u)}>{t('edit')}</button>
      </li>
    {/each}
  </ul>
</section>

{#if editing}
  {const current = $derived(editing)}
  <Dialog title={current === 'new' ? t('addUser') : t('editUser')} onclose={() => (editing = null)}>
    <form onsubmit={submit} autocomplete="off">
      <label>{t('username')}<input bind:value={form.username} required maxlength="64" autocapitalize="off" /></label>
      <label
        ><span>{t('displayName')} <small>{t('optional')}</small></span><input
          bind:value={form.display_name}
          maxlength="100"
        /></label
      >
      <label
        ><span>{t('email')} <small>{t('optional')}</small></span><input type="email" bind:value={form.email} /><small
          >{t('emailHint')}</small
        ></label
      >
      <label
        >{t('role')}<select bind:value={form.role}>
          <option value="user">{t('user')}</option>
          <option value="admin">{t('admin')}</option>
        </select></label
      >
      <label
        ><span>{t('password')} <small>{t('optional')}</small></span><input
          type="password"
          bind:value={form.password}
          minlength="10"
          autocomplete="new-password"
        /><small
          >{current !== 'new' && current.has_password ? t('passwordKeep') : t('passwordOptional')}
          {t('passwordHint')}.</small
        ></label
      >
      <label class="check"
        ><input type="checkbox" bind:checked={form.active} /><span>{t('active')}</span></label
      >
      {#if formError}<p class="error" role="alert">{formError}</p>{/if}
      <div class="actions">
        {#if current !== 'new' && current.id !== app.user?.id}
          <button
            type="button"
            class="danger"
            onclick={() => {
              removing = current
              editing = null
            }}>{t('delete')}</button
          >
        {/if}
        <button class="primary" disabled={busy}>{t('save')}</button>
      </div>
    </form>
  </Dialog>
{/if}
{#if removing}
  {const target = $derived(removing)}
  <Confirm
    title={t('deleteUser')}
    text={t('deleteUserText', { name: target.display_name || target.username })}
    action={t('delete')}
    onclose={() => (removing = null)}
    onconfirm={async () => {
      await del(`/users/${target.id}`)
      removing = null
      load()
    }}
  />
{/if}

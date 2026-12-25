<script lang="ts">
  import Dialog from './Dialog.svelte'
  import { errorText, t } from './i18n.svelte'

  let {
    title,
    text,
    action,
    onconfirm,
    onclose,
  }: { title: string; text: string; action: string; onconfirm: () => Promise<void>; onclose: () => void } = $props()

  let busy = $state(false)
  let error = $state('')

  async function confirm() {
    busy = true
    error = ''
    try {
      await onconfirm()
    } catch (e) {
      error = errorText(e)
    }
    busy = false
  }
</script>

<Dialog {title} {onclose}>
  <p>{text}</p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="actions">
    <button type="button" onclick={onclose}>{t('cancel')}</button>
    <button type="button" class="danger" disabled={busy} onclick={confirm}>{action}</button>
  </div>
</Dialog>

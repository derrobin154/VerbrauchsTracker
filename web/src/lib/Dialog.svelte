<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'
  import { t } from './i18n.svelte'

  let { title, onclose, wide = false, children }: { title: string; onclose: () => void; wide?: boolean; children: Snippet } =
    $props()

  function open(node: HTMLDialogElement) {
    node.showModal()
    document.documentElement.classList.add('has-dialog')
    return () => {
      document.documentElement.classList.toggle('has-dialog', document.querySelectorAll('dialog[open]').length > 1)
    }
  }
</script>

<dialog
  {@attach open}
  class={{ wide }}
  aria-label={title}
  oncancel={(e) => {
    // File inputs send a cancel event too, which bubbles up to here.
    if (e.target !== e.currentTarget) return
    e.preventDefault()
    onclose()
  }}
>
  <header>
    <h2>{title}</h2>
    <button type="button" class="icon" aria-label={t('close')} onclick={onclose}><Icon name="close" /></button>
  </header>
  <div class="content">{@render children()}</div>
</dialog>

<style>
  dialog {
    width: min(30rem, 100vw - 2rem);
    max-width: none;
    max-height: min(46rem, 100dvh - 2rem);
    margin: auto;
    padding: 0;
    border: 1px solid var(--line);
    border-radius: 16px;
    background: var(--surface);
    color: var(--text);
    overflow: auto;
    overscroll-behavior: contain;
  }
  dialog.wide {
    width: min(56rem, 100vw - 2rem);
  }
  dialog::backdrop {
    background: rgb(0 0 0 / 0.45);
  }
  header {
    position: sticky;
    top: 0;
    z-index: 1;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.75rem 0.75rem 0.75rem 1.25rem;
    background: var(--surface);
  }
  h2 {
    margin: 0;
  }
  .content {
    padding: 0.25rem 1.25rem 1.25rem;
  }
  @media (max-width: 40rem) {
    dialog,
    dialog.wide {
      width: 100vw;
      max-height: 94dvh;
      margin: auto 0 0;
      border-width: 1px 0 0;
      border-radius: 16px 16px 0 0;
    }
    .content {
      padding-bottom: calc(1.25rem + env(safe-area-inset-bottom));
    }
  }
</style>

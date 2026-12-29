<script lang="ts">
  import { t } from './i18n.svelte'

  let { value = $bindable() }: { value: string } = $props()

  // Medium tones that stand out on the light and the dark background.
  const presets = [
    ['red', '#e5484d'],
    ['orange', '#f0801a'],
    ['yellow', '#d9a900'],
    ['green', '#3a9d4f'],
    ['teal', '#12a594'],
    ['blue', '#338ced'],
    ['purple', '#8e5bd0'],
    ['pink', '#dd4a94'],
  ] as const

  const custom = $derived(value !== '' && !presets.some(([, hex]) => hex === value))
</script>

<fieldset>
  <legend>{t('color')} <small>{t('optional')}</small></legend>
  <div class="swatches">
    <label class="swatch none" title={t('noColor')}
      ><input type="radio" name="color" value="" aria-label={t('noColor')} bind:group={value} /></label
    >
    {#each presets as [name, hex] (hex)}
      <label class="swatch" title={t(name)} style:--swatch={hex}
        ><input type="radio" name="color" value={hex} aria-label={t(name)} bind:group={value} /></label
      >
    {/each}
    <label class={['swatch', 'custom', { chosen: custom }]} title={t('customColor')} style:--swatch={custom ? value : null}
      ><input
        type="color"
        aria-label={t('customColor')}
        value={value || '#338ced'}
        oninput={(e) => (value = e.currentTarget.value)}
      /></label
    >
  </div>
</fieldset>

<style>
  fieldset {
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    padding: 0;
    font-size: 0.9375rem;
    font-weight: 550;
  }
  .swatches {
    display: flex;
    flex-wrap: wrap;
    margin: 0.125rem -0.375rem 0;
  }
  /* The circle is smaller than the area that reacts to a tap. */
  .swatch {
    position: relative;
    display: block;
    width: 44px;
    height: 44px;
    border-radius: 50%;
    cursor: pointer;
  }
  .swatch::before {
    content: '';
    position: absolute;
    inset: 8px;
    border-radius: 50%;
    background: var(--swatch);
  }
  .none::before {
    border: 1px solid var(--line-strong);
    background: linear-gradient(135deg, transparent 47%, var(--danger) 47% 53%, transparent 53%);
  }
  .custom:not(.chosen)::before {
    background: conic-gradient(#e5484d, #d9a900, #3a9d4f, #12a594, #338ced, #8e5bd0, #e5484d);
  }
  .swatch:has(:checked)::after,
  .chosen::after {
    content: '';
    position: absolute;
    inset: 4px;
    border: 2px solid var(--text);
    border-radius: 50%;
  }
  .swatch:has(:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
  input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    min-height: 0;
    margin: 0;
    padding: 0;
    opacity: 0;
    cursor: pointer;
  }
</style>

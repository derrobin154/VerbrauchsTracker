<script lang="ts" module>
  const paths = {
    electricity: 'M13 2 5 13.5h6L10 22l9-12h-6.5L13 2Z',
    gas: 'M12 2.5c.6 3.6 5.5 6 5.5 11.2a5.5 5.5 0 0 1-11 0c0-2 .9-3.4 2-4.7.4 1.3 1 2 1.9 2.5C10.200 8 10.500 5 12 2.500Z',
    water: 'M12 3c3.500 4.200 6 7.300 6 10.700a6 6 0 0 1-12 0C6 10.300 8.500 7.200 12 3Z',
    heat: 'M10 13.800V5a2 2 0 1 1 4 0v8.800a4.200 4.200 0 1 1-4 0ZM12 9v8',
    gauge: 'M4.500 17.500a9 9 0 1 1 15 0M12 14l4-5M12 14h.01',
    home: 'M4 11 12 4l8 7v8.500a.5.5 0 0 1-.5.5H15v-6H9v6H4.500a.5.5 0 0 1-.5-.5V11Z',
    chart: 'M5 20v-7M12 20V4M19 20v-11',
    settings: 'M4 7h9M17 7h3M4 17h3M11 17h9M15 4.800v4.400M9 14.800v4.400',
    plus: 'M12 5v14M5 12h14',
    back: 'm14.500 5-7 7 7 7',
    close: 'm6 6 12 12M18 6 6 18',
    camera: 'M4 8.500A1.500 1.500 0 0 1 5.500 7H8l1.500-2.500h5L16 7h2.500A1.500 1.500 0 0 1 20 8.500v9a1.500 1.500 0 0 1-1.500 1.500h-13A1.500 1.500 0 0 1 4 17.500v-9ZM12 16a3.200 3.200 0 1 0 0-6.400 3.200 3.200 0 0 0 0 6.400Z',
    download: 'M12 4v11M7.500 11l4.500 4.500 4.500-4.500M5 20h14',
    upload: 'M12 15V4M7.500 8.500 12 4l4.500 4.500M5 20h14',
    warning: 'M12 4 2.800 19.500h18.400L12 4ZM12 10v4.500M12 17h.01',
    edit: 'm5 19 .8-3.800L16 5l3 3L8.800 18.200 5 19Z',
    sun: 'M12 16.500a4.500 4.500 0 1 0 0-9 4.500 4.500 0 0 0 0 9ZM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.400 1.400M17.600 17.600 19 19M5 19l1.400-1.400M17.600 6.400 19 5',
    moon: 'M20 14.500A8.500 8.500 0 0 1 9.500 4a8.500 8.500 0 1 0 10.500 10.500Z',
  }
  export type IconName = keyof typeof paths
</script>

<script lang="ts">
  let { name }: { name: string } = $props()
  const path = $derived(paths[name as IconName] ?? paths.gauge)
</script>

<svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><path d={path} /></svg>

<style>
  svg {
    fill: none;
    stroke: currentColor;
    stroke-width: 1.8;
    stroke-linecap: round;
    stroke-linejoin: round;
    flex: none;
  }
</style>

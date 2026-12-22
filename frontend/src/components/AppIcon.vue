<script setup>
defineProps({ name: { type: String, default: 'arrow' }, size: { type: [Number, String], default: 20 } })
const paths = {
  about: 'M15 8a3 3 0 1 1-6 0 3 3 0 0 1 6 0ZM6 20v-2a6 6 0 0 1 12 0v2M3 9V4h4m10 0h4v5M3 15v5h4m10 0h4v-5',
  friends: 'M10 7a3 3 0 1 1-6 0 3 3 0 0 1 6 0ZM20 7a3 3 0 1 1-6 0 3 3 0 0 1 6 0ZM2 20v-2a5 5 0 0 1 10 0v2m0 0v-2a5 5 0 0 1 10 0v2',
  bilibili: 'm7 2 3 3m7-3-3 3M5 5h14a2 2 0 0 1 2 2v12H3V7a2 2 0 0 1 2-2Zm2 5v3m10-3v3m-8 3 3 1 3-1M6 19v2m12-2v2',
  minus: 'M5 12h14',
  terminal: 'm4 6 6 6-6 6m9 0h7',
  mail: 'M3 5h18v14H3V5Zm0 0 9 7 9-7',
  mouse: 'M12 3a6 6 0 0 0-6 6v6a6 6 0 0 0 12 0V9a6 6 0 0 0-6-6Zm0 0v6',
  keyboard: 'M3 5h18v14H3V5Zm4 4h.01M11 9h.01M15 9h.01M18 9h.01M7 12h.01M11 12h.01M15 12h.01M18 12h.01M7 15h10',
  menu: 'M4 7h16M4 12h16M4 17h16',
  sidebar: 'M4 4h16v16H4zM10 4v16',
  doubleChevron: 'm7 7 5 5-5 5m6-10 5 5-5 5',
  search: 'M16 16l5 5M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Z',
  sun: 'M16 12a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM12 2v2m0 16v2M2 12h2m16 0h2M4.93 4.93l1.42 1.42m11.3 11.3 1.42 1.42M4.93 19.07l1.42-1.42m11.3-11.3 1.42-1.42',
  moon: 'M20.9 13.2A9 9 0 0 1 10.8 3.1a9 9 0 1 0 10.1 10.1Z',
  arrow: 'M5 12h14m-6-6 6 6-6 6',
  back: 'M19 12H5m6-6-6 6 6 6',
  external: 'M14 3h7v7M21 3 10 14M10 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-5',
  book: 'M12 5v16m0-16C8 2 4 3 2 4v16c4-2 7-1 10 1 3-2 6-3 10-1V4c-2-1-6-2-10 1Z',
  code: 'm8 7-5 5 5 5m8-10 5 5-5 5m-3-14-2 18',
  chevron: 'm6 9 6 6 6-6',
  check: 'm5 12 4 4L19 6',
  copy: 'M8 8h12v13H8zM15 5V3H4v13h1',
  clock: 'M12 8v4l3 2M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z',
  circle: 'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z',
  grid: 'M3 3h7v7H3zm11 0h7v7h-7zM3 14h7v7H3zm11 0h7v7h-7z',
  upload: 'M12 16V3m-5 5 5-5 5 5M4 16v4a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-4',
  file: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8l-6-6Zm0 0v6h6M8 13h8m-8 4h5',
  folder: 'M3 7V5a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z',
  activity: 'M3 12h4l3-8 4 16 3-8h4',
  settings: 'M4 6h16M4 12h16M4 18h16M8 3v6m8 0v6m-7 0v6',
  info: 'M12 11v6m0-10v.01M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z',
  close: 'm6 6 12 12M6 18 18 6',
  download: 'M12 3v13m-5-5 5 5 5-5M4 17v4h16v-4',
  github: 'M9 19c-4.3 1.4-4.3-2.5-6-3m12 6v-3.9c0-1.1-.1-1.6-.6-2.1 3.3-.4 6.6-1.6 6.6-7A5.5 5.5 0 0 0 19.5 5c.2-1 .2-2-.1-3 0 0-1.3-.4-4.1 1.5a14 14 0 0 0-7.4 0C5.1 1.6 3.8 2 3.8 2c-.3 1-.3 2-.1 3A5.5 5.5 0 0 0 2.2 9c0 5.4 3.3 6.6 6.6 7-.5.5-.8 1.3-.8 2.1V22',
}
</script>

<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"><path :d="paths[name] || paths.arrow" /></svg>
</template>

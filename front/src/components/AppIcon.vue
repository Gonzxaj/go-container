<script setup>
defineProps({
  name: { type: String, required: true },
  size: { type: [Number, String], default: 18 },
})
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.75"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <template v-if="name === 'users'">
      <circle cx="8" cy="8" r="3" />
      <path d="M2.5 19.5c0-3.6 2.5-6.5 5.5-6.5s5.5 2.9 5.5 6.5" />
      <circle cx="17" cy="8" r="2.3" />
      <path d="M14.8 13.3c2.2.4 4.2 2.6 4.7 6.2" />
    </template>

    <template v-else-if="name === 'box'">
      <path d="M3 8l9-4.5L21 8v8l-9 4.5L3 16z" />
      <path d="M3 8l9 4.5 9-4.5" />
      <path d="M12 12.5V21" />
    </template>

    <template v-else-if="name === 'image'">
      <rect x="3" y="4" width="18" height="16" rx="2" />
      <circle cx="8.5" cy="9.5" r="1.5" />
      <path d="M21 16.5l-5.5-5.5a1.5 1.5 0 00-2.1 0L5 19" />
    </template>

    <template v-else-if="name === 'share'">
      <circle cx="6" cy="12" r="2.2" />
      <circle cx="18" cy="6" r="2.2" />
      <circle cx="18" cy="18" r="2.2" />
      <path d="M8 11l8-4M8 13l8 4" />
    </template>

    <template v-else-if="name === 'database'">
      <ellipse cx="12" cy="6" rx="7" ry="3" />
      <path d="M5 6v6c0 1.7 3.1 3 7 3s7-1.3 7-3V6" />
      <path d="M5 12v6c0 1.7 3.1 3 7 3s7-1.3 7-3v-6" />
    </template>

    <template v-else-if="name === 'logout'">
      <path d="M9 4H5a1 1 0 00-1 1v14a1 1 0 001 1h4" />
      <path d="M15 16l4-4-4-4" />
      <path d="M19 12H9" />
    </template>

    <template v-else-if="name === 'chevron'">
      <path d="M14.5 6l-6 6 6 6" />
    </template>

    <template v-else-if="name === 'pencil'">
      <path d="M4 20l1-4.2L15.6 5.2a1.5 1.5 0 012.1 0l1.1 1.1a1.5 1.5 0 010 2.1L8.2 19 4 20z" />
      <path d="M13.8 6.6l3.6 3.6" />
    </template>

    <template v-else-if="name === 'trash'">
      <path d="M4 7h16" />
      <path d="M9 7V4.5A1.5 1.5 0 0110.5 3h3A1.5 1.5 0 0115 4.5V7" />
      <path d="M6 7l1 13a1 1 0 001 1h8a1 1 0 001-1l1-13" />
    </template>

    <template v-else-if="name === 'power'">
      <path d="M12 3v8" />
      <path d="M6.5 6.5a7.5 7.5 0 1011 0" />
    </template>

    <template v-else-if="name === 'play'">
      <path d="M6 4.5v15l13-7.5z" />
    </template>

    <template v-else-if="name === 'square'">
      <rect x="6" y="6" width="12" height="12" rx="1.5" />
    </template>

    <template v-else-if="name === 'check'">
      <path d="M4.5 12.5l5 5 10-11" />
    </template>

    <template v-else-if="name === 'x'">
      <path d="M5 5l14 14M19 5L5 19" />
    </template>

    <template v-else-if="name === 'arrow-left'">
      <path d="M19 12H5" />
      <path d="M11 6l-6 6 6 6" />
    </template>

    <template v-else-if="name === 'activity'">
      <path d="M3 12h4l2 7 4-14 2 7h6" />
    </template>

    <template v-else-if="name === 'restart'">
      <path d="M3 12a9 9 0 0115-6.7" />
      <path d="M18 3v4.3h-4.3" />
      <path d="M21 12a9 9 0 01-15 6.7" />
      <path d="M6 21v-4.3h4.3" />
    </template>

    <template v-else-if="name === 'terminal'">
      <rect x="3" y="4" width="18" height="16" rx="2" />
      <path d="M7 10l3 2.5L7 15" />
      <path d="M12 15h5" />
    </template>

    <template v-else-if="name === 'chevron-down'">
      <path d="M6 9l6 6 6-6" />
    </template>

    <template v-else-if="name === 'alert-triangle'">
      <path d="M12 3.5l9 16h-18z" />
      <path d="M12 10v4" />
      <path d="M12 17.2v.1" />
    </template>

    <template v-else-if="name === 'check-circle'">
      <circle cx="12" cy="12" r="9" />
      <path d="M8 12.5l3 3 5-6" />
    </template>

    <template v-else-if="name === 'sun'">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 3v2.2M12 18.8V21M4.4 4.4l1.55 1.55M18.05 18.05l1.55 1.55M3 12h2.2M18.8 12H21M4.4 19.6l1.55-1.55M18.05 5.95l1.55-1.55" />
    </template>

    <template v-else-if="name === 'moon'">
      <path d="M20 14.5A8.5 8.5 0 119.5 4a6.8 6.8 0 1010.5 10.5z" />
    </template>

    <template v-else-if="name === 'plus'">
      <path d="M12 5v14M5 12h14" />
    </template>

    <template v-else-if="name === 'menu'">
      <path d="M4 6h16M4 12h16M4 18h16" />
    </template>

    <template v-else-if="name === 'zap'">
      <path d="M13 2L4 14h6l-1 8 9-12h-6z" />
    </template>

    <template v-else-if="name === 'download'">
      <path d="M12 3v12" />
      <path d="M7 10l5 5 5-5" />
      <path d="M4 20h16" />
    </template>

    <template v-else-if="name === 'layers'">
      <path d="M12 3l9 5-9 5-9-5z" />
      <path d="M3 13l9 5 9-5" />
    </template>

    <template v-else-if="name === 'book'">
      <path d="M4 5.5C4 4.7 4.7 4 5.5 4H12v16H5.5A1.5 1.5 0 014 18.5v-13z" />
      <path d="M20 5.5c0-.8-.7-1.5-1.5-1.5H12v16h6.5a1.5 1.5 0 001.5-1.5v-13z" />
    </template>
  </svg>
</template>

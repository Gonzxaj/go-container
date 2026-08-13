<script setup>
import { computed } from 'vue'
import { marked } from 'marked'

import readmeRaw from '../../README.md?raw'

const html = computed(() => marked.parse(readmeRaw))
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <span class="eyebrow">Docs</span>
        <h1>About</h1>
      </div>
    </div>

    <div class="card markdown-body" v-html="html" />
  </div>
</template>

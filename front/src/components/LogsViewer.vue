<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'

import { containerLogs, containerLogsUrl } from '../api/docker'
import { apiErrorMessage } from '../api/client'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  containerId: { type: String, required: true },
})

const containerEl = ref(null)
const mode = ref('live')
const connected = ref(false)
const error = ref('')

let term = null
let fitAddon = null
let socket = null

function setupTerm() {
  term = new Terminal({ convertEol: true, disableStdin: true, cursorBlink: false })
  fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.open(containerEl.value)
  fitAddon.fit()
  window.addEventListener('resize', handleWindowResize)
}

function handleWindowResize() {
  fitAddon?.fit()
}

function connectLive() {
  error.value = ''
  socket = new WebSocket(containerLogsUrl(props.containerId, { tail: 200 }))
  socket.onopen = () => {
    connected.value = true
  }
  socket.onmessage = (event) => {
    term.write(event.data)
  }
  socket.onclose = () => {
    connected.value = false
  }
  socket.onerror = () => {
    error.value = 'WebSocket error'
  }
}

function disconnectLive() {
  socket?.close()
  socket = null
  connected.value = false
}

async function loadSnapshot() {
  error.value = ''
  try {
    const text = await containerLogs(props.containerId, { tail: 200 })
    term.clear()
    term.write(text)
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

function setMode(next) {
  if (mode.value === next) return
  if (mode.value === 'live') disconnectLive()
  mode.value = next
  term.clear()
  if (next === 'live') connectLive()
  else loadSnapshot()
}

onMounted(() => {
  setupTerm()
  connectLive()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleWindowResize)
  disconnectLive()
  term?.dispose()
})
</script>

<template>
  <div class="terminal-window">
    <div class="terminal-chrome">
      <span class="terminal-dot" /><span class="terminal-dot" /><span class="terminal-dot" />
      <div class="mode-toggle">
        <button type="button" :class="{ active: mode === 'live' }" @click="setMode('live')">Live</button>
        <button type="button" :class="{ active: mode === 'snapshot' }" @click="setMode('snapshot')">Snapshot</button>
      </div>
      <span class="live-indicator" :class="{ live: mode === 'live' && connected }">
        {{ mode === 'live' ? (connected ? 'Streaming' : 'Connecting…') : 'Snapshot · last 200 lines' }}
      </span>
      <button v-if="mode === 'snapshot'" type="button" class="icon-btn icon-btn-sm" title="Refresh" @click="loadSnapshot">
        <AppIcon name="restart" :size="13" />
      </button>
    </div>
    <p v-if="error" role="alert" class="alert alert-error" style="margin: 12px">{{ error }}</p>
    <div ref="containerEl" class="terminal-body"></div>
  </div>
</template>

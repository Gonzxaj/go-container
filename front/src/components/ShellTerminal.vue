<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'

import { containerShellUrl, resizeExec } from '../api/docker'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  containerId: { type: String, required: true },
  cmd: { type: String, default: '/bin/sh' },
})

const emit = defineEmits(['closed'])

const containerEl = ref(null)
const connected = ref(false)
const error = ref('')

let term = null
let fitAddon = null
let socket = null
let execId = null

function sendResize() {
  if (!execId || !fitAddon) return
  const { cols, rows } = term
  resizeExec(execId, cols, rows).catch(() => {})
}

function connect() {
  term = new Terminal({ convertEol: true, cursorBlink: true })
  fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.open(containerEl.value)
  fitAddon.fit()

  socket = new WebSocket(containerShellUrl(props.containerId, props.cmd))
  socket.binaryType = 'arraybuffer'

  let readyReceived = false

  socket.onmessage = (event) => {
    if (!readyReceived) {
      readyReceived = true
      try {
        const control = JSON.parse(event.data)
        execId = control.exec_id
        connected.value = true
        sendResize()
      } catch {
        error.value = 'Unexpected handshake from server'
      }
      return
    }
    const data = event.data instanceof ArrayBuffer ? new Uint8Array(event.data) : event.data
    term.write(data)
  }

  socket.onclose = () => {
    connected.value = false
    term.write('\r\n[connection closed]\r\n')
    emit('closed')
  }

  socket.onerror = () => {
    error.value = 'WebSocket error'
  }

  term.onData((data) => {
    if (socket.readyState === WebSocket.OPEN) {
      socket.send(data)
    }
  })

  window.addEventListener('resize', handleWindowResize)
}

function handleWindowResize() {
  fitAddon?.fit()
  sendResize()
}

function handleClose() {
  emit('closed')
}

onMounted(connect)

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleWindowResize)
  socket?.close()
  term?.dispose()
})
</script>

<template>
  <div class="terminal-window">
    <div class="terminal-chrome">
      <span class="terminal-dot" /><span class="terminal-dot" /><span class="terminal-dot" />
      <span class="live-indicator" :class="{ live: connected }">{{ connected ? 'Connected' : 'Connecting…' }}</span>
      <button type="button" class="icon-btn icon-btn-sm" title="Close shell" @click="handleClose">
        <AppIcon name="x" :size="13" />
      </button>
    </div>
    <p v-if="error" role="alert" class="alert alert-error" style="margin: 12px">{{ error }}</p>
    <div ref="containerEl" class="terminal-body"></div>
  </div>
</template>

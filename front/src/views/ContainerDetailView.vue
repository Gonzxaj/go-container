<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Disclosure, DisclosureButton, DisclosurePanel, Tab, TabGroup, TabList, TabPanel, TabPanels } from '@headlessui/vue'

import {
  containerStats,
  deleteContainer,
  inspectContainer,
  restartContainer,
  startContainer,
  stopContainer,
} from '../api/docker'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import { stateBadgeClass } from '../utils/badge'
import { formatBytes, formatPercent } from '../utils/format'
import AppIcon from '../components/AppIcon.vue'
import LogsViewer from '../components/LogsViewer.vue'
import ShellTerminal from '../components/ShellTerminal.vue'

const STATS_INTERVAL_MS = 2500

const route = useRoute()
const router = useRouter()
const containerId = route.params.id

const inspectData = ref(null)
const statsRaw = ref(null)
const statsError = ref('')
const error = ref('')
const shellCmd = ref('/bin/sh')
const shellOpen = ref(false)

let statsTimer = null

async function fetchInspect() {
  error.value = ''
  try {
    inspectData.value = await inspectContainer(containerId)
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function pollStats() {
  try {
    statsRaw.value = await containerStats(containerId)
    statsError.value = ''
  } catch (err) {
    statsError.value = apiErrorMessage(err)
  }
}

function startStatsPolling() {
  pollStats()
  statsTimer = setInterval(pollStats, STATS_INTERVAL_MS)
}

function stopStatsPolling() {
  if (statsTimer) clearInterval(statsTimer)
  statsTimer = null
}

async function handleStart() {
  await startContainer(containerId)
  await fetchInspect()
}

async function handleStop() {
  await stopContainer(containerId)
  await fetchInspect()
}

async function handleRestart() {
  await restartContainer(containerId)
  await fetchInspect()
}

async function handleDelete() {
  const ok = await confirmAction({
    title: 'Delete container',
    message: 'This will permanently remove this container. This action cannot be undone.',
    confirmLabel: 'Delete',
  })
  if (!ok) return
  await deleteContainer(containerId)
  router.push({ name: 'containers' })
}

const cpuPercent = computed(() => {
  const s = statsRaw.value
  if (!s?.cpu_stats || !s?.precpu_stats) return null
  const cpuDelta = s.cpu_stats.cpu_usage.total_usage - s.precpu_stats.cpu_usage.total_usage
  const systemDelta = s.cpu_stats.system_cpu_usage - s.precpu_stats.system_cpu_usage
  const cpuCount = s.cpu_stats.online_cpus || s.cpu_stats.cpu_usage.percpu_usage?.length || 1
  if (systemDelta <= 0 || cpuDelta < 0) return 0
  return (cpuDelta / systemDelta) * cpuCount * 100
})

const memUsedBytes = computed(() => {
  const mem = statsRaw.value?.memory_stats
  if (!mem?.usage) return null
  const cache = mem.stats?.cache ?? mem.stats?.inactive_file ?? 0
  return mem.usage - cache
})

const memLimitBytes = computed(() => statsRaw.value?.memory_stats?.limit ?? null)

const memPercent = computed(() => {
  if (!memUsedBytes.value || !memLimitBytes.value) return null
  return (memUsedBytes.value / memLimitBytes.value) * 100
})

const networkTotals = computed(() => {
  const nets = statsRaw.value?.networks
  if (!nets) return null
  return Object.values(nets).reduce(
    (acc, n) => ({ rx: acc.rx + (n.rx_bytes || 0), tx: acc.tx + (n.tx_bytes || 0) }),
    { rx: 0, tx: 0 },
  )
})

const blockTotals = computed(() => {
  const entries = statsRaw.value?.blkio_stats?.io_service_bytes_recursive
  if (!entries?.length) return null
  return entries.reduce(
    (acc, e) => {
      if (e.op === 'Read') acc.read += e.value
      if (e.op === 'Write') acc.write += e.value
      return acc
    },
    { read: 0, write: 0 },
  )
})

const pidsCurrent = computed(() => statsRaw.value?.pids_stats?.current ?? null)

const isRunning = computed(() => inspectData.value?.State?.Status === 'running')

function barClass(value) {
  return value !== null && value >= 85 ? 'stat-bar-fill danger' : 'stat-bar-fill'
}

function formatDate(value) {
  if (!value) return '—'
  return new Date(value).toLocaleString()
}

onMounted(() => {
  fetchInspect()
  startStatsPolling()
})

onBeforeUnmount(stopStatsPolling)
</script>

<template>
  <div class="page">
    <p class="section-gap">
      <RouterLink to="/containers" class="back-link">
        <AppIcon name="arrow-left" :size="15" />
        Back to containers
      </RouterLink>
    </p>

    <div class="page-header">
      <div>
        <span class="eyebrow">Container</span>
        <h1>{{ inspectData?.Name?.replace(/^\//, '') ?? containerId.slice(0, 12) }}</h1>
      </div>
    </div>

    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <section v-if="inspectData" class="card section-gap">
      <div class="btn-row" style="margin-bottom: 20px; align-items: center">
        <span class="badge" :class="stateBadgeClass(inspectData.State?.Status)">{{ inspectData.State?.Status }}</span>
        <code>{{ inspectData.Config?.Image }}</code>
      </div>
      <div class="btn-row">
        <button v-if="!isRunning" type="button" class="icon-btn primary" title="Start" @click="handleStart">
          <AppIcon name="play" :size="16" />
        </button>
        <template v-else>
          <button type="button" class="icon-btn" title="Stop" @click="handleStop">
            <AppIcon name="square" :size="16" />
          </button>
          <button type="button" class="icon-btn" title="Restart" @click="handleRestart">
            <AppIcon name="restart" :size="16" />
          </button>
        </template>
        <button type="button" class="icon-btn danger" title="Delete" @click="handleDelete">
          <AppIcon name="trash" :size="16" />
        </button>
      </div>

      <dl class="meta-grid section-gap" style="margin-top: 24px">
        <div>
          <dt>Created</dt>
          <dd>{{ formatDate(inspectData.Created) }}</dd>
        </div>
        <div>
          <dt>Restart count</dt>
          <dd>{{ inspectData.RestartCount ?? 0 }}</dd>
        </div>
        <div>
          <dt>Platform</dt>
          <dd>{{ inspectData.Platform ?? '—' }}</dd>
        </div>
        <div>
          <dt>Command</dt>
          <dd>{{ inspectData.Config?.Cmd?.join(' ') || inspectData.Path || '—' }}</dd>
        </div>
      </dl>
    </section>

    <section class="card section-gap">
      <TabGroup>
        <TabList class="tab-list">
          <Tab v-slot="{ selected }" as="template">
            <button type="button" class="tab-trigger" :class="{ 'is-selected': selected }">Stats</button>
          </Tab>
          <Tab v-slot="{ selected }" as="template">
            <button type="button" class="tab-trigger" :class="{ 'is-selected': selected }">Logs</button>
          </Tab>
        </TabList>

        <TabPanels>
          <TabPanel>
            <div class="btn-row" style="justify-content: flex-end; margin-bottom: 16px">
              <span class="live-indicator" :class="{ live: isRunning && !statsError }">
                {{ isRunning && !statsError ? 'Live' : 'Idle' }}
              </span>
            </div>

            <p v-if="!isRunning" class="table-empty" style="padding: 8px 0">
              Container is not running. Start it to see live resource usage.
            </p>
            <p v-else-if="statsError" class="table-empty" style="padding: 8px 0">
              {{ statsError }}
            </p>
            <div v-else-if="statsRaw" class="stat-grid">
              <div class="stat-tile">
                <span class="stat-label">CPU</span>
                <span class="stat-value">{{ formatPercent(cpuPercent) }}</span>
                <div class="stat-bar"><div :class="barClass(cpuPercent)" :style="{ width: `${Math.min(cpuPercent ?? 0, 100)}%` }" /></div>
              </div>
              <div class="stat-tile">
                <span class="stat-label">Memory</span>
                <span class="stat-value">{{ formatPercent(memPercent) }}</span>
                <span class="stat-sub">{{ formatBytes(memUsedBytes) }} / {{ formatBytes(memLimitBytes) }}</span>
                <div class="stat-bar"><div :class="barClass(memPercent)" :style="{ width: `${Math.min(memPercent ?? 0, 100)}%` }" /></div>
              </div>
              <div class="stat-tile">
                <span class="stat-label">Network RX / TX</span>
                <span class="stat-value" style="font-size: 15px">
                  {{ formatBytes(networkTotals?.rx) }} &darr; / {{ formatBytes(networkTotals?.tx) }} &uarr;
                </span>
              </div>
              <div class="stat-tile">
                <span class="stat-label">Block I/O read / write</span>
                <span class="stat-value" style="font-size: 15px">
                  {{ formatBytes(blockTotals?.read) }} / {{ formatBytes(blockTotals?.write) }}
                </span>
              </div>
              <div class="stat-tile">
                <span class="stat-label">PIDs</span>
                <span class="stat-value">{{ pidsCurrent ?? '—' }}</span>
              </div>
            </div>
          </TabPanel>

          <TabPanel>
            <LogsViewer :container-id="containerId" />
          </TabPanel>
        </TabPanels>
      </TabGroup>
    </section>

    <section class="card section-gap">
      <h2 class="section-gap">Shell</h2>
      <div v-if="!shellOpen" class="form-grid">
        <div class="form-field grow">
          <label for="shell-cmd">Command</label>
          <input id="shell-cmd" v-model="shellCmd" placeholder="/bin/sh" />
        </div>
        <button type="button" class="btn btn-primary" @click="shellOpen = true">
          Open shell
          <span class="btn-icon">&rarr;</span>
        </button>
      </div>
      <ShellTerminal v-else :container-id="containerId" :cmd="shellCmd" @closed="shellOpen = false" />
    </section>

    <Disclosure v-slot="{ open }" as="div" class="disclosure-card">
      <DisclosureButton class="disclosure-button" :class="{ 'is-open': open }">
        Full inspect
        <AppIcon name="chevron-down" :size="15" />
      </DisclosureButton>
      <DisclosurePanel class="disclosure-panel">
        <pre>{{ JSON.stringify(inspectData, null, 2) }}</pre>
      </DisclosurePanel>
    </Disclosure>
  </div>
</template>

<style scoped>
.back-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-muted);
  text-decoration: none;
  transition: color 240ms var(--ease);
}

.back-link:hover {
  color: var(--text);
}
</style>

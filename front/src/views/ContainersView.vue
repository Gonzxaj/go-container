<script setup>
import { computed, onMounted, ref } from 'vue'

import {
  deleteContainer,
  listContainers,
  restartContainer,
  startContainer,
  stopContainer,
} from '../api/docker'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import { stateBadgeClass } from '../utils/badge'
import AppIcon from '../components/AppIcon.vue'
import ViewHeader from '../components/ViewHeader.vue'

const PAGE_SIZE = 20

const containers = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')

const hasMore = computed(() => page.value < pages.value)

async function fetchPage(targetPage, size, { append = false } = {}) {
  const data = await listContainers(targetPage, size)
  containers.value = append ? [...containers.value, ...data.results] : data.results
  page.value = data.page
  pages.value = data.pages
  total.value = data.total
}

async function loadInitial() {
  error.value = ''
  loading.value = true
  try {
    await fetchPage(1, PAGE_SIZE)
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  if (!hasMore.value) return
  error.value = ''
  loadingMore.value = true
  try {
    await fetchPage(page.value + 1, PAGE_SIZE, { append: true })
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    loadingMore.value = false
  }
}

// Re-fetches everything currently on screen in one request, so a mutation
// on any card refreshes the whole loaded window without losing "load more" progress.
async function refreshLoaded() {
  error.value = ''
  try {
    await fetchPage(1, Math.min(Math.max(containers.value.length, PAGE_SIZE), 100))
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleStart(container) {
  try {
    await startContainer(container.Id)
    await refreshLoaded()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleStop(container) {
  try {
    await stopContainer(container.Id)
    await refreshLoaded()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleRestart(container) {
  try {
    await restartContainer(container.Id)
    await refreshLoaded()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleDelete(container) {
  const name = container.Names?.[0]?.replace(/^\//, '') ?? container.Id
  const ok = await confirmAction({
    title: 'Delete container',
    message: `This will permanently remove "${name}". This action cannot be undone.`,
    confirmLabel: 'Delete',
  })
  if (!ok) return
  try {
    await deleteContainer(container.Id)
    await refreshLoaded()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleForceDelete(container) {
  const name = container.Names?.[0]?.replace(/^\//, '') ?? container.Id
  const ok = await confirmAction({
    title: 'Force delete container',
    message: `This will kill "${name}" if it's running and remove it immediately. This action cannot be undone.`,
    confirmLabel: 'Force delete',
  })
  if (!ok) return
  try {
    await deleteContainer(container.Id, { force: true })
    await refreshLoaded()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(loadInitial)
</script>

<template>
  <ViewHeader eyebrow="Docker" title="Containers" />
  <div class="page">
    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <div class="card-grid">
      <div v-for="c in containers" :key="c.Id" class="container-card">
        <div class="container-card-head">
          <span class="badge" :class="stateBadgeClass(c.State)">{{ c.State }}</span>
          <div class="btn-row">
            <button
              v-if="c.State !== 'running'"
              type="button"
              class="icon-btn primary icon-btn-sm"
              title="Start"
              @click="handleStart(c)"
            >
              <AppIcon name="play" :size="14" />
            </button>
            <template v-else>
              <button type="button" class="icon-btn icon-btn-sm" title="Stop" @click="handleStop(c)">
                <AppIcon name="square" :size="14" />
              </button>
              <button type="button" class="icon-btn icon-btn-sm" title="Restart" @click="handleRestart(c)">
                <AppIcon name="restart" :size="14" />
              </button>
            </template>
            <button type="button" class="icon-btn danger icon-btn-sm" title="Delete" @click="handleDelete(c)">
              <AppIcon name="trash" :size="14" />
            </button>
            <button
              type="button"
              class="icon-btn danger icon-btn-sm"
              title="Force delete (kill if running)"
              @click="handleForceDelete(c)"
            >
              <AppIcon name="zap" :size="14" />
            </button>
          </div>
        </div>

        <RouterLink :to="`/containers/${c.Id}`" class="container-card-name">
          {{ c.Names?.[0]?.replace(/^\//, '') ?? c.Id.slice(0, 12) }}
        </RouterLink>
        <code class="container-card-image">{{ c.Image }}</code>
        <p class="container-card-status">{{ c.Status }}</p>
      </div>
    </div>

    <p v-if="!containers.length && !loading" class="table-empty">No containers found.</p>

    <div v-if="containers.length" class="load-more-row">
      <span class="load-more-hint">{{ containers.length }} of {{ total }} containers</span>
      <button v-if="hasMore" type="button" class="btn btn-secondary" :disabled="loadingMore" @click="loadMore">
        {{ loadingMore ? 'Loading…' : 'Load more' }}
      </button>
    </div>
  </div>
</template>

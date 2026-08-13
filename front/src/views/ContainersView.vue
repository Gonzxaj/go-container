<script setup>
import { onMounted, ref } from 'vue'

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
import AppSelect from '../components/AppSelect.vue'

const PAGE_SIZES = ['10', '20', '50']

const containers = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const pageSize = ref(10)
const error = ref('')

async function fetchContainers(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listContainers(targetPage, pageSize.value)
    containers.value = data.results
    page.value = data.page
    pages.value = data.pages
    total.value = data.total
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

function handlePageSizeChange(value) {
  pageSize.value = Number(value)
  fetchContainers(1)
}

async function handleStart(container) {
  try {
    await startContainer(container.Id)
    await fetchContainers()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleStop(container) {
  try {
    await stopContainer(container.Id)
    await fetchContainers()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleRestart(container) {
  try {
    await restartContainer(container.Id)
    await fetchContainers()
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
    await fetchContainers()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchContainers)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <span class="eyebrow">Docker</span>
        <h1>Containers</h1>
      </div>
    </div>

    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Image</th>
            <th>State</th>
            <th>Status</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in containers" :key="c.Id">
            <td>
              <RouterLink :to="`/containers/${c.Id}`">{{ c.Names?.[0]?.replace(/^\//, '') ?? c.Id.slice(0, 12) }}</RouterLink>
            </td>
            <td><code>{{ c.Image }}</code></td>
            <td><span class="badge" :class="stateBadgeClass(c.State)">{{ c.State }}</span></td>
            <td>{{ c.Status }}</td>
            <td>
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
              </div>
            </td>
          </tr>
          <tr v-if="!containers.length">
            <td colspan="5" class="table-empty">No containers found.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <div class="page-size-control">
        <span>Rows per page</span>
        <AppSelect :model-value="String(pageSize)" :options="PAGE_SIZES" @update:model-value="handlePageSizeChange" />
      </div>
      <div class="pagination-nav">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchContainers(page - 1)">Previous</button>
        <span>Page {{ page }} / {{ pages }} · {{ total }} containers</span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchContainers(page + 1)">Next</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'

import { deleteImage, listImages } from '../api/docker'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import { formatBytes } from '../utils/format'
import AppIcon from '../components/AppIcon.vue'
import AppSelect from '../components/AppSelect.vue'
import ViewHeader from '../components/ViewHeader.vue'

const PAGE_SIZES = ['10', '20', '50']

const images = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const pageSize = ref(10)
const error = ref('')

async function fetchImages(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listImages(targetPage, pageSize.value)
    images.value = data.results
    page.value = data.page
    pages.value = data.pages
    total.value = data.total
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

function handlePageSizeChange(value) {
  pageSize.value = Number(value)
  fetchImages(1)
}

async function handleDelete(image) {
  const name = image.RepoTags?.[0] ?? image.Id
  const ok = await confirmAction({
    title: 'Delete image',
    message: `This will permanently remove "${name}". This action cannot be undone.`,
    confirmLabel: 'Delete',
  })
  if (!ok) return
  try {
    await deleteImage(image.Id)
    await fetchImages()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleForceDelete(image) {
  const name = image.RepoTags?.[0] ?? image.Id
  const ok = await confirmAction({
    title: 'Force delete image',
    message: `This will remove "${name}" even if it's used by stopped containers or other tags. This action cannot be undone.`,
    confirmLabel: 'Force delete',
  })
  if (!ok) return
  try {
    await deleteImage(image.Id, { force: true })
    await fetchImages()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchImages)
</script>

<template>
  <ViewHeader eyebrow="Docker" title="Images" />
  <div class="page">
    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Repo tags</th>
            <th>Size</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="img in images" :key="img.Id">
            <td><code>{{ img.RepoTags?.join(', ') || img.Id.slice(0, 19) }}</code></td>
            <td>{{ formatBytes(img.Size) }}</td>
            <td>
              <div class="btn-row">
                <button type="button" class="icon-btn danger icon-btn-sm" title="Delete" @click="handleDelete(img)">
                  <AppIcon name="trash" :size="14" />
                </button>
                <button
                  type="button"
                  class="icon-btn danger icon-btn-sm"
                  title="Force delete (even if in use)"
                  @click="handleForceDelete(img)"
                >
                  <AppIcon name="zap" :size="14" />
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!images.length">
            <td colspan="3" class="table-empty">No images found.</td>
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
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchImages(page - 1)">Previous</button>
        <span>Page {{ page }} / {{ pages }} · {{ total }} images</span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchImages(page + 1)">Next</button>
      </div>
    </div>
  </div>
</template>

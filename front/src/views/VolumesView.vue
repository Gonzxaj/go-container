<script setup>
import { onMounted, reactive, ref } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'

import { createVolume, deleteVolume, listVolumes } from '../api/docker'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import AppIcon from '../components/AppIcon.vue'
import AppSelect from '../components/AppSelect.vue'
import ViewHeader from '../components/ViewHeader.vue'

const PAGE_SIZES = ['10', '20', '50']

const volumes = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const pageSize = ref(10)
const error = ref('')

const createOpen = ref(false)
const createForm = reactive({ Name: '', Driver: 'local' })
const createError = ref('')

async function fetchVolumes(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listVolumes(targetPage, pageSize.value)
    volumes.value = data.results
    page.value = data.page
    pages.value = data.pages
    total.value = data.total
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

function handlePageSizeChange(value) {
  pageSize.value = Number(value)
  fetchVolumes(1)
}

async function handleCreate() {
  createError.value = ''
  try {
    await createVolume({ ...createForm })
    createForm.Name = ''
    createOpen.value = false
    await fetchVolumes()
  } catch (err) {
    createError.value = apiErrorMessage(err)
  }
}

async function handleDelete(volume) {
  const ok = await confirmAction({
    title: 'Delete volume',
    message: `This will permanently remove "${volume.Name}". This action cannot be undone.`,
    confirmLabel: 'Delete',
  })
  if (!ok) return
  try {
    await deleteVolume(volume.Name)
    await fetchVolumes()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleForceDelete(volume) {
  const ok = await confirmAction({
    title: 'Force delete volume',
    message: `This will remove "${volume.Name}" even if it's in use. This action cannot be undone.`,
    confirmLabel: 'Force delete',
  })
  if (!ok) return
  try {
    await deleteVolume(volume.Name, { force: true })
    await fetchVolumes()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchVolumes)
</script>

<template>
  <ViewHeader eyebrow="Docker" title="Volumes">
    <template #actions>
      <button type="button" class="btn btn-primary" @click="createOpen = true">
        <AppIcon name="plus" :size="15" />
        New volume
      </button>
    </template>
  </ViewHeader>
  <div class="page">
    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <TransitionRoot appear :show="createOpen" as="template">
      <Dialog @close="createOpen = false">
        <TransitionChild
          as="template"
          enter-active-class="fade-enter-active"
          enter-from-class="fade-enter-from"
          leave-active-class="fade-leave-active"
          leave-to-class="fade-leave-to"
        >
          <div class="dialog-overlay" />
        </TransitionChild>

        <div class="dialog-wrap">
          <TransitionChild
            as="template"
            enter-active-class="pop-enter-active"
            enter-from-class="pop-enter-from"
            leave-active-class="pop-leave-active"
            leave-to-class="pop-leave-to"
          >
            <DialogPanel class="dialog-panel dialog-panel-form">
              <DialogTitle as="h2" class="section-gap">New volume</DialogTitle>
              <p v-if="createError" role="alert" class="alert alert-error">{{ createError }}</p>
              <form @submit.prevent="handleCreate">
                <div class="form-field section-gap">
                  <label for="vol-name">Name</label>
                  <input id="vol-name" v-model="createForm.Name" required />
                </div>
                <div class="form-field">
                  <label for="vol-driver">Driver</label>
                  <input id="vol-driver" v-model="createForm.Driver" placeholder="local" />
                </div>
                <div class="dialog-actions">
                  <button type="button" class="btn btn-secondary" @click="createOpen = false">Cancel</button>
                  <button type="submit" class="btn btn-primary">
                    Create
                    <span class="btn-icon">&rarr;</span>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </Dialog>
    </TransitionRoot>

    <div class="card-grid volume-grid">
      <article v-for="vol in volumes" :key="vol.Name" class="container-card">
        <div class="container-card-head">
          <h2 class="container-card-name volume-name">{{ vol.Name }}</h2>
          <div class="btn-row">
            <button type="button" class="icon-btn danger icon-btn-sm" title="Delete" @click="handleDelete(vol)">
              <AppIcon name="trash" :size="14" />
            </button>
            <button
              type="button"
              class="icon-btn danger icon-btn-sm"
              title="Force delete (even if in use)"
              @click="handleForceDelete(vol)"
            >
              <AppIcon name="zap" :size="14" />
            </button>
          </div>
        </div>

        <code class="volume-mountpoint">{{ vol.Mountpoint }}</code>

        <div class="volume-meta">
          <span>Driver <strong>{{ vol.Driver }}</strong></span>
        </div>
      </article>
    </div>

    <p v-if="!volumes.length" class="table-empty">No volumes found.</p>

    <div class="pagination">
      <div class="page-size-control">
        <span>Rows per page</span>
        <AppSelect :model-value="String(pageSize)" :options="PAGE_SIZES" @update:model-value="handlePageSizeChange" />
      </div>
      <div class="pagination-nav">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchVolumes(page - 1)">Previous</button>
        <span>Page {{ page }} / {{ pages }} &middot; {{ total }} volumes</span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchVolumes(page + 1)">Next</button>
      </div>
    </div>
  </div>
</template>

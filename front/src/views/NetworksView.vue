<script setup>
import { onMounted, reactive, ref } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'

import { createNetwork, deleteNetwork, listNetworks } from '../api/docker'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import AppIcon from '../components/AppIcon.vue'
import AppSelect from '../components/AppSelect.vue'
import ViewHeader from '../components/ViewHeader.vue'

const PAGE_SIZES = ['10', '20', '50']

const networks = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const pageSize = ref(10)
const error = ref('')

const createOpen = ref(false)
const createForm = reactive({ Name: '', Driver: 'bridge' })
const createError = ref('')

async function fetchNetworks(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listNetworks(targetPage, pageSize.value)
    networks.value = data.results
    page.value = data.page
    pages.value = data.pages
    total.value = data.total
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

function handlePageSizeChange(value) {
  pageSize.value = Number(value)
  fetchNetworks(1)
}

async function handleCreate() {
  createError.value = ''
  try {
    await createNetwork({ ...createForm })
    createForm.Name = ''
    createOpen.value = false
    await fetchNetworks()
  } catch (err) {
    createError.value = apiErrorMessage(err)
  }
}

async function handleDelete(network) {
  const ok = await confirmAction({
    title: 'Delete network',
    message: `This will permanently remove "${network.Name}". This action cannot be undone.`,
    confirmLabel: 'Delete',
  })
  if (!ok) return
  try {
    await deleteNetwork(network.Id)
    await fetchNetworks()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleForceDelete(network) {
  const ok = await confirmAction({
    title: 'Force delete network',
    message: `This will disconnect every container attached to "${network.Name}" and remove it. This action cannot be undone.`,
    confirmLabel: 'Force delete',
  })
  if (!ok) return
  try {
    await deleteNetwork(network.Id, { force: true })
    await fetchNetworks()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchNetworks)
</script>

<template>
  <ViewHeader eyebrow="Docker" title="Networks">
    <template #actions>
      <button type="button" class="btn btn-primary" @click="createOpen = true">
        <AppIcon name="plus" :size="15" />
        New network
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
              <DialogTitle as="h2" class="section-gap">New network</DialogTitle>
              <p v-if="createError" role="alert" class="alert alert-error">{{ createError }}</p>
              <form @submit.prevent="handleCreate">
                <div class="form-field section-gap">
                  <label for="net-name">Name</label>
                  <input id="net-name" v-model="createForm.Name" required />
                </div>
                <div class="form-field">
                  <label for="net-driver">Driver</label>
                  <input id="net-driver" v-model="createForm.Driver" placeholder="bridge" />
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

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Driver</th>
            <th>Scope</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="net in networks" :key="net.Id">
            <td>{{ net.Name }}</td>
            <td><code>{{ net.Driver }}</code></td>
            <td>{{ net.Scope }}</td>
            <td>
              <div class="btn-row">
                <button type="button" class="icon-btn danger icon-btn-sm" title="Delete" @click="handleDelete(net)">
                  <AppIcon name="trash" :size="14" />
                </button>
                <button
                  type="button"
                  class="icon-btn danger icon-btn-sm"
                  title="Force delete (disconnects attached containers)"
                  @click="handleForceDelete(net)"
                >
                  <AppIcon name="zap" :size="14" />
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!networks.length">
            <td colspan="4" class="table-empty">No networks found.</td>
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
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchNetworks(page - 1)">Previous</button>
        <span>Page {{ page }} / {{ pages }} &middot; {{ total }} networks</span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchNetworks(page + 1)">Next</button>
      </div>
    </div>
  </div>
</template>

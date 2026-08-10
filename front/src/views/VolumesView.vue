<script setup>
import { onMounted, reactive, ref } from 'vue'

import { createVolume, deleteVolume, listVolumes } from '../api/docker'
import { apiErrorMessage } from '../api/client'
import AppIcon from '../components/AppIcon.vue'

const volumes = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const error = ref('')

const createForm = reactive({ Name: '', Driver: 'local' })
const createError = ref('')

async function fetchVolumes(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listVolumes(targetPage)
    volumes.value = data.results
    page.value = data.page
    pages.value = data.pages
    total.value = data.total
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleCreate() {
  createError.value = ''
  try {
    await createVolume({ ...createForm })
    createForm.Name = ''
    await fetchVolumes()
  } catch (err) {
    createError.value = apiErrorMessage(err)
  }
}

async function handleDelete(volume) {
  if (!confirm(`Delete volume ${volume.Name}?`)) return
  try {
    await deleteVolume(volume.Name)
    await fetchVolumes()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchVolumes)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <span class="eyebrow">Docker</span>
        <h1>Volumes</h1>
      </div>
    </div>

    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <section class="card section-gap">
      <h2 class="section-gap">Create volume</h2>
      <p v-if="createError" role="alert" class="alert alert-error">{{ createError }}</p>
      <form class="form-grid" @submit.prevent="handleCreate">
        <div class="form-field grow">
          <label for="vol-name">Name</label>
          <input id="vol-name" v-model="createForm.Name" required />
        </div>
        <div class="form-field grow">
          <label for="vol-driver">Driver</label>
          <input id="vol-driver" v-model="createForm.Driver" placeholder="local" />
        </div>
        <button type="submit" class="btn btn-primary">
          Create
          <span class="btn-icon">&rarr;</span>
        </button>
      </form>
    </section>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Driver</th>
            <th>Mountpoint</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="vol in volumes" :key="vol.Name">
            <td>{{ vol.Name }}</td>
            <td><code>{{ vol.Driver }}</code></td>
            <td><code>{{ vol.Mountpoint }}</code></td>
            <td>
              <button type="button" class="icon-btn danger icon-btn-sm" title="Delete" @click="handleDelete(vol)">
                <AppIcon name="trash" :size="14" />
              </button>
            </td>
          </tr>
          <tr v-if="!volumes.length">
            <td colspan="4" class="table-empty">No volumes found.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchVolumes(page - 1)">Previous</button>
      <span>Page {{ page }} / {{ pages }} &middot; {{ total }} volumes</span>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchVolumes(page + 1)">Next</button>
    </div>
  </div>
</template>

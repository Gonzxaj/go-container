<script setup>
import { onMounted, reactive, ref } from 'vue'

import { createNetwork, deleteNetwork, listNetworks } from '../api/docker'
import { apiErrorMessage } from '../api/client'
import AppIcon from '../components/AppIcon.vue'

const networks = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const error = ref('')

const createForm = reactive({ Name: '', Driver: 'bridge' })
const createError = ref('')

async function fetchNetworks(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listNetworks(targetPage)
    networks.value = data.results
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
    await createNetwork({ ...createForm })
    createForm.Name = ''
    await fetchNetworks()
  } catch (err) {
    createError.value = apiErrorMessage(err)
  }
}

async function handleDelete(network) {
  if (!confirm(`Delete network ${network.Name}?`)) return
  try {
    await deleteNetwork(network.Id)
    await fetchNetworks()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchNetworks)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <span class="eyebrow">Docker</span>
        <h1>Networks</h1>
      </div>
    </div>

    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <section class="card section-gap">
      <h2 class="section-gap">Create network</h2>
      <p v-if="createError" role="alert" class="alert alert-error">{{ createError }}</p>
      <form class="form-grid" @submit.prevent="handleCreate">
        <div class="form-field grow">
          <label for="net-name">Name</label>
          <input id="net-name" v-model="createForm.Name" required />
        </div>
        <div class="form-field grow">
          <label for="net-driver">Driver</label>
          <input id="net-driver" v-model="createForm.Driver" placeholder="bridge" />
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
              <button type="button" class="icon-btn danger icon-btn-sm" title="Delete" @click="handleDelete(net)">
                <AppIcon name="trash" :size="14" />
              </button>
            </td>
          </tr>
          <tr v-if="!networks.length">
            <td colspan="4" class="table-empty">No networks found.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchNetworks(page - 1)">Previous</button>
      <span>Page {{ page }} / {{ pages }} &middot; {{ total }} networks</span>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchNetworks(page + 1)">Next</button>
    </div>
  </div>
</template>

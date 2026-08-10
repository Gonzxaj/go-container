<script setup>
import { onMounted, reactive, ref } from 'vue'

import { createUser, deactivateUser, deleteUser, listUsers, updateUser } from '../api/users'
import { apiErrorMessage } from '../api/client'
import { useAuthStore } from '../stores/auth'
import { roleBadgeClass } from '../utils/badge'
import AppIcon from '../components/AppIcon.vue'

const ROLES = ['viewer', 'editor', 'administrator']

const auth = useAuthStore()

const users = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const error = ref('')

const createForm = reactive({ username: '', email: '', password: '', role: 'viewer' })
const createError = ref('')

const editingId = ref(null)
const editForm = reactive({ username: '', email: '', password: '', role: 'viewer' })
const editError = ref('')

async function fetchUsers(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listUsers(targetPage)
    users.value = data.results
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
    await createUser({ ...createForm })
    createForm.username = ''
    createForm.email = ''
    createForm.password = ''
    createForm.role = 'viewer'
    await fetchUsers()
  } catch (err) {
    createError.value = apiErrorMessage(err)
  }
}

function canEdit(user) {
  return auth.isAdministrator || auth.user?.id === user.id
}

function startEdit(user) {
  editingId.value = user.id
  editForm.username = user.username
  editForm.email = user.email
  editForm.password = ''
  editForm.role = user.role
  editError.value = ''
}

function cancelEdit() {
  editingId.value = null
}

async function handleUpdate(id) {
  editError.value = ''
  const payload = {}
  if (editForm.username) payload.username = editForm.username
  if (editForm.email) payload.email = editForm.email
  if (editForm.password) payload.password = editForm.password
  if (auth.isAdministrator) payload.role = editForm.role

  try {
    await updateUser(id, payload)
    editingId.value = null
    await fetchUsers()
  } catch (err) {
    editError.value = apiErrorMessage(err)
  }
}

async function handleDelete(user) {
  const label = auth.user?.id === user.id ? 'deactivate your own account' : `delete ${user.username}`
  if (!confirm(`Are you sure you want to ${label}?`)) return
  try {
    await deleteUser(user.id)
    await fetchUsers()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleDeactivate(user) {
  if (!confirm(`Deactivate ${user.username}?`)) return
  try {
    await deactivateUser(user.id)
    await fetchUsers()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchUsers)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <span class="eyebrow">Access control</span>
        <h1>Users</h1>
      </div>
    </div>

    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <section v-if="auth.isAdministrator" class="card section-gap">
      <h2 class="section-gap">Create user</h2>
      <p v-if="createError" role="alert" class="alert alert-error">{{ createError }}</p>
      <form class="form-grid" @submit.prevent="handleCreate">
        <div class="form-field grow">
          <label for="new-username">Username</label>
          <input id="new-username" v-model="createForm.username" required />
        </div>
        <div class="form-field grow">
          <label for="new-email">Email</label>
          <input id="new-email" v-model="createForm.email" type="email" required />
        </div>
        <div class="form-field grow">
          <label for="new-password">Password</label>
          <input id="new-password" v-model="createForm.password" type="password" minlength="8" required />
        </div>
        <div class="form-field">
          <label for="new-role">Role</label>
          <select id="new-role" v-model="createForm.role">
            <option v-for="r in ROLES" :key="r" :value="r">{{ r }}</option>
          </select>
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
            <th>ID</th>
            <th>Username</th>
            <th>Email</th>
            <th>Role</th>
            <th>Active</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id">
            <template v-if="editingId === user.id">
              <td>{{ user.id }}</td>
              <td><input v-model="editForm.username" /></td>
              <td><input v-model="editForm.email" type="email" /></td>
              <td>
                <select v-if="auth.isAdministrator" v-model="editForm.role">
                  <option v-for="r in ROLES" :key="r" :value="r">{{ r }}</option>
                </select>
                <span v-else class="badge" :class="roleBadgeClass(user.role)">{{ user.role }}</span>
              </td>
              <td>
                <span class="badge" :class="user.is_active ? 'badge-green' : 'badge-gray'">
                  {{ user.is_active ? 'active' : 'inactive' }}
                </span>
              </td>
              <td>
                <div class="btn-row">
                  <input v-model="editForm.password" type="password" placeholder="new password" />
                  <button type="button" class="icon-btn primary icon-btn-sm" title="Save" @click="handleUpdate(user.id)">
                    <AppIcon name="check" :size="15" />
                  </button>
                  <button type="button" class="icon-btn icon-btn-sm" title="Cancel" @click="cancelEdit">
                    <AppIcon name="x" :size="15" />
                  </button>
                </div>
                <p v-if="editError" role="alert" class="alert alert-error">{{ editError }}</p>
              </td>
            </template>
            <template v-else>
              <td>{{ user.id }}</td>
              <td>{{ user.username }}</td>
              <td>{{ user.email }}</td>
              <td><span class="badge" :class="roleBadgeClass(user.role)">{{ user.role }}</span></td>
              <td>
                <span class="badge" :class="user.is_active ? 'badge-green' : 'badge-gray'">
                  {{ user.is_active ? 'active' : 'inactive' }}
                </span>
              </td>
              <td>
                <div class="btn-row">
                  <button
                    v-if="canEdit(user)"
                    type="button"
                    class="icon-btn icon-btn-sm"
                    title="Edit"
                    @click="startEdit(user)"
                  >
                    <AppIcon name="pencil" :size="15" />
                  </button>
                  <button
                    v-if="canEdit(user)"
                    type="button"
                    class="icon-btn danger icon-btn-sm"
                    :title="auth.user?.id === user.id ? 'Deactivate account' : 'Delete'"
                    @click="handleDelete(user)"
                  >
                    <AppIcon name="trash" :size="15" />
                  </button>
                  <button
                    v-if="auth.isAdministrator && auth.user?.id !== user.id"
                    type="button"
                    class="icon-btn icon-btn-sm"
                    title="Deactivate"
                    @click="handleDeactivate(user)"
                  >
                    <AppIcon name="power" :size="15" />
                  </button>
                </div>
              </td>
            </template>
          </tr>
          <tr v-if="!users.length">
            <td colspan="6" class="table-empty">No users found.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchUsers(page - 1)">Previous</button>
      <span>Page {{ page }} / {{ pages }} · {{ total }} users</span>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchUsers(page + 1)">Next</button>
    </div>
  </div>
</template>

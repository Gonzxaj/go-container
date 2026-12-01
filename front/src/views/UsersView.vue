<script setup>
import { onMounted, reactive, ref } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'

import { createUser, deactivateUser, deleteUser, listUsers, updateUser } from '../api/users'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import { useAuthStore } from '../stores/auth'
import { roleBadgeClass } from '../utils/badge'
import AppIcon from '../components/AppIcon.vue'
import AppSelect from '../components/AppSelect.vue'
import ViewHeader from '../components/ViewHeader.vue'

const ROLES = ['viewer', 'editor', 'administrator']
const PAGE_SIZES = ['10', '20', '50']

const auth = useAuthStore()

const users = ref([])
const page = ref(1)
const pages = ref(1)
const total = ref(0)
const pageSize = ref(10)
const error = ref('')

const createOpen = ref(false)
const createForm = reactive({ username: '', email: '', password: '', role: 'viewer' })
const createError = ref('')

const editOpen = ref(false)
const editingId = ref(null)
const editForm = reactive({ username: '', email: '', password: '', role: 'viewer' })
const editError = ref('')

async function fetchUsers(targetPage = page.value) {
  error.value = ''
  try {
    const data = await listUsers(targetPage, pageSize.value)
    users.value = data.results
    page.value = data.page
    pages.value = data.pages
    total.value = data.total
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

function handlePageSizeChange(value) {
  pageSize.value = Number(value)
  fetchUsers(1)
}

async function handleCreate() {
  createError.value = ''
  try {
    await createUser({ ...createForm })
    createForm.username = ''
    createForm.email = ''
    createForm.password = ''
    createForm.role = 'viewer'
    createOpen.value = false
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
  editOpen.value = true
}

function cancelEdit() {
  editOpen.value = false
  editingId.value = null
}

async function handleUpdate() {
  editError.value = ''
  const payload = {}
  if (editForm.username) payload.username = editForm.username
  if (editForm.email) payload.email = editForm.email
  if (editForm.password) payload.password = editForm.password
  if (auth.isAdministrator) payload.role = editForm.role

  try {
    await updateUser(editingId.value, payload)
    editOpen.value = false
    editingId.value = null
    await fetchUsers()
  } catch (err) {
    editError.value = apiErrorMessage(err)
  }
}

async function handleDelete(user) {
  const isSelf = auth.user?.id === user.id
  const ok = await confirmAction({
    title: isSelf ? 'Deactivate your account' : 'Delete user',
    message: isSelf
      ? 'This will deactivate your own account and you will be signed out.'
      : `This will permanently remove "${user.username}". This action cannot be undone.`,
    confirmLabel: isSelf ? 'Deactivate' : 'Delete',
  })
  if (!ok) return
  try {
    await deleteUser(user.id)
    await fetchUsers()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleDeactivate(user) {
  const ok = await confirmAction({
    title: 'Deactivate user',
    message: `"${user.username}" will no longer be able to sign in.`,
    confirmLabel: 'Deactivate',
  })
  if (!ok) return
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
  <ViewHeader eyebrow="Access control" title="Users">
    <template #actions>
      <button v-if="auth.isAdministrator" type="button" class="btn btn-primary" @click="createOpen = true">
        <AppIcon name="plus" :size="15" />
        New user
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
              <DialogTitle as="h2" class="section-gap">New user</DialogTitle>
              <p v-if="createError" role="alert" class="alert alert-error">{{ createError }}</p>
              <form @submit.prevent="handleCreate">
                <div class="form-field section-gap">
                  <label for="new-username">Username</label>
                  <input id="new-username" v-model="createForm.username" required />
                </div>
                <div class="form-field section-gap">
                  <label for="new-email">Email</label>
                  <input id="new-email" v-model="createForm.email" type="email" required />
                </div>
                <div class="form-field section-gap">
                  <label for="new-password">Password</label>
                  <input id="new-password" v-model="createForm.password" type="password" minlength="8" required />
                </div>
                <div class="form-field">
                  <label>Role</label>
                  <AppSelect v-model="createForm.role" :options="ROLES" />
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

    <TransitionRoot appear :show="editOpen" as="template">
      <Dialog @close="cancelEdit">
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
              <DialogTitle as="h2" class="section-gap">Edit user</DialogTitle>
              <p v-if="editError" role="alert" class="alert alert-error">{{ editError }}</p>
              <form @submit.prevent="handleUpdate">
                <div class="form-field section-gap">
                  <label for="edit-username">Username</label>
                  <input id="edit-username" v-model="editForm.username" />
                </div>
                <div class="form-field section-gap">
                  <label for="edit-email">Email</label>
                  <input id="edit-email" v-model="editForm.email" type="email" />
                </div>
                <div class="form-field section-gap">
                  <label for="edit-password">New password</label>
                  <input id="edit-password" v-model="editForm.password" type="password" placeholder="Leave blank to keep current" />
                </div>
                <div v-if="auth.isAdministrator" class="form-field">
                  <label>Role</label>
                  <AppSelect v-model="editForm.role" :options="ROLES" />
                </div>
                <div class="dialog-actions">
                  <button type="button" class="btn btn-secondary" @click="cancelEdit">Cancel</button>
                  <button type="submit" class="btn btn-primary">
                    Save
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
          </tr>
          <tr v-if="!users.length">
            <td colspan="6" class="table-empty">No users found.</td>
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
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="fetchUsers(page - 1)">Previous</button>
        <span>Page {{ page }} / {{ pages }} · {{ total }} users</span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="page >= pages" @click="fetchUsers(page + 1)">Next</button>
      </div>
    </div>
  </div>
</template>

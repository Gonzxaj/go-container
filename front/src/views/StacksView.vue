<script setup>
import { onMounted, ref } from 'vue'

import { deleteStack, listStacks, startStack, stopStack } from '../api/stacks'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import { stackStatusBadgeClass } from '../utils/badge'
import AppIcon from '../components/AppIcon.vue'
import ViewHeader from '../components/ViewHeader.vue'

const stacks = ref([])
const error = ref('')
const loading = ref(false)

async function fetchStacks() {
  error.value = ''
  loading.value = true
  try {
    const data = await listStacks()
    stacks.value = data.results
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    loading.value = false
  }
}

async function handleStart(stack) {
  try {
    await startStack(stack.name)
    await fetchStacks()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleStop(stack) {
  try {
    await stopStack(stack.name)
    await fetchStacks()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleDelete(stack) {
  const ok = await confirmAction({
    title: 'Remove stack',
    message: `This will run "docker compose down" for "${stack.name}" and delete it. This action cannot be undone.`,
    confirmLabel: 'Remove',
  })
  if (!ok) return
  try {
    await deleteStack(stack.name)
    await fetchStacks()
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(fetchStacks)
</script>

<template>
  <ViewHeader eyebrow="Docker" title="Stacks">
    <template #actions>
      <RouterLink to="/stacks/new" class="btn btn-primary">
        <AppIcon name="plus" :size="16" />
        New stack
      </RouterLink>
    </template>
  </ViewHeader>
  <div class="page">
    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <div class="card-grid">
      <div v-for="s in stacks" :key="s.id" class="container-card">
        <div class="container-card-head">
          <span class="badge" :class="stackStatusBadgeClass(s.status)">{{ s.status }}</span>
          <div class="btn-row">
            <button
              v-if="s.status !== 'running'"
              type="button"
              class="icon-btn primary icon-btn-sm"
              title="Start"
              @click="handleStart(s)"
            >
              <AppIcon name="play" :size="14" />
            </button>
            <button v-else type="button" class="icon-btn icon-btn-sm" title="Stop" @click="handleStop(s)">
              <AppIcon name="square" :size="14" />
            </button>
            <button type="button" class="icon-btn danger icon-btn-sm" title="Remove" @click="handleDelete(s)">
              <AppIcon name="trash" :size="14" />
            </button>
          </div>
        </div>

        <RouterLink :to="`/stacks/${s.name}`" class="container-card-name">{{ s.name }}</RouterLink>
        <p v-if="s.last_error" class="container-card-status" style="color: var(--danger)">
          {{ s.last_error.slice(0, 140) }}
        </p>
      </div>
    </div>

    <p v-if="!stacks.length && !loading" class="table-empty">No stacks found.</p>
  </div>
</template>

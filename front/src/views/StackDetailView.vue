<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import {
  createStack,
  deleteStack,
  forceDeployStack,
  getStack,
  pullStack,
  startStack,
  stopStack,
  updateStack,
} from '../api/stacks'
import { apiErrorMessage } from '../api/client'
import { confirmAction } from '../composables/useConfirm'
import { stackStatusBadgeClass } from '../utils/badge'
import AppIcon from '../components/AppIcon.vue'
import ViewHeader from '../components/ViewHeader.vue'

const DEFAULT_COMPOSE = `services:\n  app:\n    image: nginx:alpine\n    restart: unless-stopped\n    ports:\n      - "8080:80"\n`

const route = useRoute()
const router = useRouter()

const isNew = computed(() => !route.params.name)

const name = ref('')
const compose = ref(isNew.value ? DEFAULT_COMPOSE : '')
const envVars = ref('')
const status = ref(null)
const lastOutput = ref('')
const lastError = ref('')
const error = ref('')
const loading = ref(false)
const saving = ref(false)
const pulling = ref(false)
const forceDeploying = ref(false)

const busy = computed(() => saving.value || pulling.value || forceDeploying.value)

async function load() {
  if (isNew.value) return
  loading.value = true
  error.value = ''
  try {
    const stack = await getStack(route.params.name)
    compose.value = stack.compose
    envVars.value = stack.env_vars
    status.value = stack.status
    lastOutput.value = stack.last_output
    lastError.value = stack.last_error
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    loading.value = false
  }
}

function applyResult(stack) {
  status.value = stack.status
  lastOutput.value = stack.last_output
  lastError.value = stack.last_error
}

async function handleSubmit() {
  error.value = ''
  saving.value = true
  try {
    if (isNew.value) {
      const stack = await createStack({ name: name.value, compose: compose.value, env_vars: envVars.value })
      router.push({ name: 'stack-detail', params: { name: stack.name } })
    } else {
      const stack = await updateStack(route.params.name, { compose: compose.value, env_vars: envVars.value })
      applyResult(stack)
    }
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    saving.value = false
  }
}

async function handleStart() {
  error.value = ''
  try {
    applyResult(await startStack(route.params.name))
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handleStop() {
  error.value = ''
  try {
    applyResult(await stopStack(route.params.name))
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

async function handlePull() {
  error.value = ''
  pulling.value = true
  try {
    applyResult(await pullStack(route.params.name))
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    pulling.value = false
  }
}

async function handleForceDeploy() {
  const ok = await confirmAction({
    title: 'Force redeploy',
    message: `This removes "${route.params.name}"'s containers and images, rebuilds every service from scratch with no build cache, and brings it back up. Can take a while.`,
    confirmLabel: 'Force redeploy',
  })
  if (!ok) return
  error.value = ''
  forceDeploying.value = true
  try {
    applyResult(await forceDeployStack(route.params.name))
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    forceDeploying.value = false
  }
}

async function handleDelete() {
  const ok = await confirmAction({
    title: 'Remove stack',
    message: `This will run "docker compose down" for "${route.params.name}" and delete it. This action cannot be undone.`,
    confirmLabel: 'Remove',
  })
  if (!ok) return
  try {
    await deleteStack(route.params.name)
    router.push({ name: 'stacks' })
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(load)
</script>

<template>
  <ViewHeader eyebrow="Stack" :title="isNew ? 'New stack' : route.params.name">
    <template v-if="!isNew" #actions>
      <span class="badge" :class="stackStatusBadgeClass(status)">{{ status }}</span>
      <button
        v-if="status !== 'running'"
        type="button"
        class="icon-btn primary"
        title="Start"
        :disabled="busy"
        @click="handleStart"
      >
        <AppIcon name="play" :size="16" />
      </button>
      <button v-else type="button" class="icon-btn" title="Stop" :disabled="busy" @click="handleStop">
        <AppIcon name="square" :size="16" />
      </button>
      <button
        type="button"
        class="icon-btn"
        title="Pull latest images & redeploy"
        :disabled="busy"
        @click="handlePull"
      >
        <AppIcon name="download" :size="16" />
      </button>
      <button
        type="button"
        class="icon-btn danger"
        title="Force redeploy: rebuild everything from scratch, no cache"
        :disabled="busy"
        @click="handleForceDeploy"
      >
        <AppIcon name="zap" :size="16" />
      </button>
      <button type="button" class="icon-btn danger" title="Remove" :disabled="busy" @click="handleDelete">
        <AppIcon name="trash" :size="16" />
      </button>
    </template>
  </ViewHeader>
  <div class="page">
    <p class="section-gap">
      <RouterLink to="/stacks" class="back-link">
        <AppIcon name="arrow-left" :size="15" />
        Back to stacks
      </RouterLink>
    </p>

    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>
    <p v-if="pulling" class="alert" style="border-color: var(--border); background: var(--surface-alt); color: var(--text-muted)">
      Pulling latest images and redeploying…
    </p>
    <p
      v-if="forceDeploying"
      class="alert"
      style="border-color: var(--border); background: var(--surface-alt); color: var(--text-muted)"
    >
      Tearing down, rebuilding from scratch and redeploying — this can take a while…
    </p>

    <form class="card section-gap" @submit.prevent="handleSubmit">
      <div v-if="isNew" class="form-grid section-gap">
        <div class="form-field grow">
          <label for="stack-name">Name</label>
          <input
            id="stack-name"
            v-model="name"
            placeholder="my-stack"
            pattern="[a-z0-9][a-z0-9_-]*"
            title="Lowercase letters, digits, - and _, starting with a letter or digit"
            required
          />
        </div>
      </div>

      <div class="form-field section-gap">
        <label for="stack-compose">docker-compose.yml</label>
        <textarea
          id="stack-compose"
          v-model="compose"
          class="code-editor"
          rows="16"
          spellcheck="false"
          required
        ></textarea>
      </div>

      <div class="form-field section-gap">
        <label for="stack-env">Environment variables (.env format — one KEY=VALUE per line)</label>
        <textarea
          id="stack-env"
          v-model="envVars"
          class="code-editor code-editor-sm"
          rows="6"
          spellcheck="false"
          placeholder="DB_PASSWORD=secret"
        ></textarea>
      </div>

      <button type="submit" class="btn btn-primary" :disabled="busy">
        {{ saving ? 'Deploying…' : isNew ? 'Deploy stack' : 'Save & redeploy' }}
      </button>
    </form>

    <section v-if="lastError" class="card section-gap">
      <h2 class="section-gap">Last error</h2>
      <pre>{{ lastError }}</pre>
    </section>
    <section v-else-if="lastOutput" class="card section-gap">
      <h2 class="section-gap">Last output</h2>
      <pre>{{ lastOutput }}</pre>
    </section>
  </div>
</template>

<style scoped>
.back-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-muted);
  text-decoration: none;
  transition: color 240ms var(--ease);
}

.back-link:hover {
  color: var(--text);
}
</style>

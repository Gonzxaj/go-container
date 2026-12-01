<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'

import { login } from '../api/auth'
import { apiErrorMessage } from '../api/client'
import { useAuthStore } from '../stores/auth'
import { useTheme } from '../composables/useTheme'
import AppIcon from '../components/AppIcon.vue'

const auth = useAuthStore()
const router = useRouter()
const { theme, toggleTheme } = useTheme()

const identifier = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleSubmit() {
  error.value = ''
  loading.value = true
  try {
    const credentials = identifier.value.includes('@')
      ? { email: identifier.value, password: password.value }
      : { username: identifier.value, password: password.value }
    const { token, user } = await login(credentials)
    auth.setSession(token, user)
    router.push({ name: 'users' })
  } catch (err) {
    error.value = apiErrorMessage(err)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-shell">
    <button
      type="button"
      class="icon-btn-outline theme-toggle-floating"
      :title="theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'"
      @click="toggleTheme"
    >
      <AppIcon :name="theme === 'dark' ? 'sun' : 'moon'" :size="16" />
    </button>
    <form class="auth-card" @submit.prevent="handleSubmit">
      <span class="eyebrow">System access</span>
      <h1>Login</h1>
      <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>
      <div class="form-field">
        <label for="identifier">Username or email</label>
        <input id="identifier" v-model="identifier" type="text" required />
      </div>
      <div class="form-field">
        <label for="password">Password</label>
        <input id="password" v-model="password" type="password" required />
      </div>
      <button type="submit" class="btn btn-primary" :disabled="loading">
        {{ loading ? 'Signing in…' : 'Login' }}
        <span class="btn-icon">&rarr;</span>
      </button>
      <p class="auth-switch">
        No account? <RouterLink to="/register">Register</RouterLink>
      </p>
    </form>
  </div>
</template>

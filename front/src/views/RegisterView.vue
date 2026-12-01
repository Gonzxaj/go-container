<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'

import { register } from '../api/auth'
import { apiErrorMessage } from '../api/client'
import { useAuthStore } from '../stores/auth'
import { useTheme } from '../composables/useTheme'
import AppIcon from '../components/AppIcon.vue'

const auth = useAuthStore()
const router = useRouter()
const { theme, toggleTheme } = useTheme()

const username = ref('')
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleSubmit() {
  error.value = ''
  loading.value = true
  try {
    const { token, user } = await register({
      username: username.value,
      email: email.value,
      password: password.value,
    })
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
      <h1>Register</h1>
      <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>
      <div class="form-field">
        <label for="username">Username</label>
        <input id="username" v-model="username" type="text" required />
      </div>
      <div class="form-field">
        <label for="email">Email</label>
        <input id="email" v-model="email" type="email" required />
      </div>
      <div class="form-field">
        <label for="password">Password (min 8 chars)</label>
        <input id="password" v-model="password" type="password" minlength="8" required />
      </div>
      <button type="submit" class="btn btn-primary" :disabled="loading">
        {{ loading ? 'Creating account…' : 'Register' }}
        <span class="btn-icon">&rarr;</span>
      </button>
      <p class="auth-switch">
        Already have an account? <RouterLink to="/login">Login</RouterLink>
      </p>
    </form>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import AppIcon from './AppIcon.vue'

const auth = useAuthStore()
const router = useRouter()

const initial = computed(() => auth.user?.username?.charAt(0)?.toUpperCase() ?? '?')

function handleLogout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <template v-if="auth.isAuthenticated">
    <nav class="mobile-nav">
      <RouterLink to="/dashboard" v-if="auth.isAdministrator">Dashboard</RouterLink>
      <RouterLink to="/containers" v-if="auth.isAdministrator">Containers</RouterLink>
      <RouterLink to="/stacks" v-if="auth.isAdministrator">Stacks</RouterLink>
      <RouterLink to="/images" v-if="auth.isAdministrator">Images</RouterLink>
      <RouterLink to="/networks" v-if="auth.isAdministrator">Networks</RouterLink>
      <RouterLink to="/volumes" v-if="auth.isAdministrator">Volumes</RouterLink>
      <RouterLink to="/">Users</RouterLink>
      <RouterLink to="/about">About</RouterLink>
    </nav>

    <aside class="sidebar">
      <RouterLink to="/dashboard" class="brand">
        <img src="/icon.svg" alt="" class="brand-icon" />
        <span>go-container</span>
      </RouterLink>

      <nav class="sidebar-nav">
        <template v-if="auth.isAdministrator">
          <RouterLink to="/dashboard">
            <AppIcon name="activity" />
            <span>Dashboard</span>
          </RouterLink>
          <RouterLink to="/containers">
            <AppIcon name="box" />
            <span>Containers</span>
          </RouterLink>
          <RouterLink to="/stacks">
            <AppIcon name="layers" />
            <span>Stacks</span>
          </RouterLink>
          <RouterLink to="/images">
            <AppIcon name="image" />
            <span>Images</span>
          </RouterLink>
          <RouterLink to="/networks">
            <AppIcon name="share" />
            <span>Networks</span>
          </RouterLink>
          <RouterLink to="/volumes">
            <AppIcon name="database" />
            <span>Volumes</span>
          </RouterLink>
        </template>
        <RouterLink to="/">
          <AppIcon name="users" />
          <span>Users</span>
        </RouterLink>
        <RouterLink to="/about">
          <AppIcon name="book" />
          <span>About</span>
        </RouterLink>
      </nav>

      <div class="sidebar-spacer" />

      <div class="sidebar-footer">
        <span class="user-avatar">{{ initial }}</span>
        <div class="whoami-block">
          <span class="whoami">{{ auth.user?.username }}</span>
          <span class="whoami-role">{{ auth.role }}</span>
        </div>
        <button type="button" class="icon-btn" title="Log out" @click="handleLogout">
          <AppIcon name="logout" :size="15" />
        </button>
      </div>
    </aside>
  </template>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { roleBadgeClass } from '../utils/badge'
import AppIcon from './AppIcon.vue'

const auth = useAuthStore()
const router = useRouter()

const collapsed = ref(localStorage.getItem('sidebar-collapsed') === 'true')

function toggleCollapsed() {
  collapsed.value = !collapsed.value
  localStorage.setItem('sidebar-collapsed', String(collapsed.value))
}

function handleLogout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <aside v-if="auth.isAuthenticated" class="sidebar" :class="{ collapsed }">
    <div class="sidebar-top">
      <span class="brand">
        <img src="/icon.svg" alt="" class="brand-icon" />
        <span v-if="!collapsed">go-container</span>
      </span>
      <button
        type="button"
        class="collapse-btn"
        :title="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
        @click="toggleCollapsed"
      >
        <AppIcon name="chevron" :size="16" :class="{ flipped: collapsed }" />
      </button>
    </div>

    <nav class="sidebar-nav">
      <RouterLink to="/" :title="collapsed ? 'Users' : undefined">
        <AppIcon name="users" />
        <span v-if="!collapsed">Users</span>
      </RouterLink>
      <template v-if="auth.isAdministrator">
        <RouterLink to="/containers" :title="collapsed ? 'Containers' : undefined">
          <AppIcon name="box" />
          <span v-if="!collapsed">Containers</span>
        </RouterLink>
        <RouterLink to="/images" :title="collapsed ? 'Images' : undefined">
          <AppIcon name="image" />
          <span v-if="!collapsed">Images</span>
        </RouterLink>
        <RouterLink to="/networks" :title="collapsed ? 'Networks' : undefined">
          <AppIcon name="share" />
          <span v-if="!collapsed">Networks</span>
        </RouterLink>
        <RouterLink to="/volumes" :title="collapsed ? 'Volumes' : undefined">
          <AppIcon name="database" />
          <span v-if="!collapsed">Volumes</span>
        </RouterLink>
      </template>
    </nav>

    <div class="sidebar-spacer" />

    <div class="sidebar-footer">
      <div v-if="!collapsed" class="whoami-block">
        <span class="whoami">{{ auth.user?.username }}</span>
        <span class="badge" :class="roleBadgeClass(auth.role)">{{ auth.role }}</span>
      </div>
      <button type="button" class="icon-btn" title="Logout" @click="handleLogout">
        <AppIcon name="logout" />
      </button>
    </div>
  </aside>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItem, MenuItems, Switch } from '@headlessui/vue'
import { useAuthStore } from '../stores/auth'
import { useTheme } from '../composables/useTheme'
import { useSidebar } from '../composables/useSidebar'
import { roleBadgeClass } from '../utils/badge'
import AppIcon from './AppIcon.vue'

const auth = useAuthStore()
const router = useRouter()
const { theme, toggleTheme } = useTheme()
const { mobileNavOpen, toggleMobileNav, closeMobileNav } = useSidebar()

const collapsed = ref(localStorage.getItem('sidebar-collapsed') === 'true')

const initial = computed(() => auth.user?.username?.charAt(0) ?? '?')
const isDark = computed(() => theme.value === 'dark')
const showLabels = computed(() => !collapsed.value || mobileNavOpen.value)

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
  <div v-if="auth.isAuthenticated" class="mobile-topbar">
    <button
      type="button"
      class="icon-btn"
      :title="mobileNavOpen ? 'Close menu' : 'Open menu'"
      @click="toggleMobileNav"
    >
      <AppIcon :name="mobileNavOpen ? 'x' : 'menu'" :size="18" />
    </button>
    <span class="brand">
      <img src="/icon.svg" alt="" class="brand-icon" />
      <span>go-container</span>
    </span>
  </div>

  <div v-if="mobileNavOpen" class="sidebar-backdrop" @click="closeMobileNav" />

  <aside v-if="auth.isAuthenticated" class="sidebar" :class="{ collapsed, 'mobile-open': mobileNavOpen }">
    <div class="sidebar-top">
      <span class="brand">
        <img src="/icon.svg" alt="" class="brand-icon" />
        <span v-if="showLabels">go-container</span>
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

    <nav class="sidebar-nav" @click="closeMobileNav">
      <RouterLink to="/" :title="collapsed ? 'Users' : undefined">
        <AppIcon name="users" />
        <span v-if="showLabels">Users</span>
      </RouterLink>
      <template v-if="auth.isAdministrator">
        <RouterLink to="/containers" :title="collapsed ? 'Containers' : undefined">
          <AppIcon name="box" />
          <span v-if="showLabels">Containers</span>
        </RouterLink>
        <RouterLink to="/images" :title="collapsed ? 'Images' : undefined">
          <AppIcon name="image" />
          <span v-if="showLabels">Images</span>
        </RouterLink>
        <RouterLink to="/networks" :title="collapsed ? 'Networks' : undefined">
          <AppIcon name="share" />
          <span v-if="showLabels">Networks</span>
        </RouterLink>
        <RouterLink to="/volumes" :title="collapsed ? 'Volumes' : undefined">
          <AppIcon name="database" />
          <span v-if="showLabels">Volumes</span>
        </RouterLink>
      </template>
      <RouterLink to="/about" :title="collapsed ? 'About' : undefined">
        <AppIcon name="book" />
        <span v-if="showLabels">About</span>
      </RouterLink>
    </nav>

    <div class="sidebar-spacer" />

    <div class="sidebar-footer">
      <Switch
        :model-value="isDark"
        class="theme-switch"
        :class="{ 'is-checked': isDark }"
        :title="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
        @update:model-value="toggleTheme"
      >
        <span class="theme-switch-thumb">
          <AppIcon :name="isDark ? 'moon' : 'sun'" :size="12" />
        </span>
      </Switch>

      <Menu as="div" class="user-menu">
        <MenuButton v-slot="{ open }" class="user-menu-trigger" :class="{ 'is-open': open }">
          <span class="user-avatar">{{ initial }}</span>
          <span v-if="showLabels" class="whoami-block">
            <span class="whoami">{{ auth.user?.username }}</span>
            <span class="badge" :class="roleBadgeClass(auth.role)">{{ auth.role }}</span>
          </span>
        </MenuButton>
        <transition
          enter-active-class="pop-enter-active"
          enter-from-class="pop-enter-from"
          leave-active-class="pop-leave-active"
          leave-to-class="pop-leave-to"
        >
          <MenuItems class="menu-panel">
            <MenuItem v-slot="{ active }">
              <button
                type="button"
                class="menu-item danger"
                :class="{ 'is-active': active }"
                @click="handleLogout"
              >
                <AppIcon name="logout" :size="15" />
                Log out
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>
    </div>
  </aside>
</template>

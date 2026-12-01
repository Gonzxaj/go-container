import { createRouter, createWebHistory } from 'vue-router'

import { useAuthStore } from '../stores/auth'
import LoginView from '../views/LoginView.vue'
import RegisterView from '../views/RegisterView.vue'
import UsersView from '../views/UsersView.vue'
import DashboardView from '../views/DashboardView.vue'
import ContainersView from '../views/ContainersView.vue'
import ContainerDetailView from '../views/ContainerDetailView.vue'
import StacksView from '../views/StacksView.vue'
import StackDetailView from '../views/StackDetailView.vue'
import ImagesView from '../views/ImagesView.vue'
import NetworksView from '../views/NetworksView.vue'
import VolumesView from '../views/VolumesView.vue'
import AboutView from '../views/AboutView.vue'
import NotFoundView from '../views/NotFoundView.vue'

const routes = [
  { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
  { path: '/register', name: 'register', component: RegisterView, meta: { public: true } },
  { path: '/', name: 'users', component: UsersView },
  { path: '/dashboard', name: 'dashboard', component: DashboardView, meta: { adminOnly: true } },
  { path: '/containers', name: 'containers', component: ContainersView, meta: { adminOnly: true } },
  {
    path: '/containers/:id',
    name: 'container-detail',
    component: ContainerDetailView,
    meta: { adminOnly: true },
  },
  { path: '/stacks', name: 'stacks', component: StacksView, meta: { adminOnly: true } },
  { path: '/stacks/new', name: 'stack-new', component: StackDetailView, meta: { adminOnly: true } },
  { path: '/stacks/:name', name: 'stack-detail', component: StackDetailView, meta: { adminOnly: true } },
  { path: '/images', name: 'images', component: ImagesView, meta: { adminOnly: true } },
  { path: '/networks', name: 'networks', component: NetworksView, meta: { adminOnly: true } },
  { path: '/volumes', name: 'volumes', component: VolumesView, meta: { adminOnly: true } },
  { path: '/about', name: 'about', component: AboutView },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  const auth = useAuthStore()

  if (!to.meta.public && !auth.isAuthenticated) {
    return { name: 'login' }
  }

  if (to.meta.adminOnly && !auth.isAdministrator) {
    return { name: 'users' }
  }

  return true
})

export default router

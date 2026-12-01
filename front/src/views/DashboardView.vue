<script setup>
import { onMounted, ref } from 'vue'

import { listContainers, listImages, listNetworks, listVolumes } from '../api/docker'
import { listStacks } from '../api/stacks'
import { apiErrorMessage } from '../api/client'
import { stateBadgeClass } from '../utils/badge'
import AppIcon from '../components/AppIcon.vue'
import ViewHeader from '../components/ViewHeader.vue'

const error = ref('')

const recentContainers = ref([])
const runningCount = ref(0)
const containersTotal = ref(0)
const stacksTotal = ref(0)
const imagesTotal = ref(0)
const networksTotal = ref(0)
const volumesTotal = ref(0)

async function loadDashboard() {
  error.value = ''
  try {
    const [containersData, stacksData, imagesData, networksData, volumesData] = await Promise.all([
      listContainers(1, 100),
      listStacks(),
      listImages(1, 1),
      listNetworks(1, 1),
      listVolumes(1, 1),
    ])

    recentContainers.value = containersData.results.slice(0, 5)
    runningCount.value = containersData.results.filter((c) => c.State === 'running').length
    containersTotal.value = containersData.total
    stacksTotal.value = stacksData.results.length
    imagesTotal.value = imagesData.total
    networksTotal.value = networksData.total
    volumesTotal.value = volumesData.total
  } catch (err) {
    error.value = apiErrorMessage(err)
  }
}

onMounted(loadDashboard)
</script>

<template>
  <ViewHeader eyebrow="Docker" title="Dashboard" />
  <div class="page">
    <p v-if="error" role="alert" class="alert alert-error">{{ error }}</p>

    <div class="summary-grid">
      <RouterLink to="/containers" class="summary-card">
        <div class="summary-card-head">
          <span>Containers</span>
          <AppIcon name="box" :size="16" />
        </div>
        <p class="summary-value">{{ runningCount }}/{{ containersTotal }}</p>
        <p class="summary-hint">running</p>
      </RouterLink>

      <RouterLink to="/stacks" class="summary-card">
        <div class="summary-card-head">
          <span>Stacks</span>
          <AppIcon name="layers" :size="16" />
        </div>
        <p class="summary-value">{{ stacksTotal }}</p>
        <p class="summary-hint">defined</p>
      </RouterLink>

      <RouterLink to="/images" class="summary-card">
        <div class="summary-card-head">
          <span>Images</span>
          <AppIcon name="image" :size="16" />
        </div>
        <p class="summary-value">{{ imagesTotal }}</p>
        <p class="summary-hint">local</p>
      </RouterLink>

      <RouterLink to="/networks" class="summary-card">
        <div class="summary-card-head">
          <span>Networks</span>
          <AppIcon name="share" :size="16" />
        </div>
        <p class="summary-value">{{ networksTotal }}</p>
        <p class="summary-hint">configured</p>
      </RouterLink>

      <RouterLink to="/volumes" class="summary-card">
        <div class="summary-card-head">
          <span>Volumes</span>
          <AppIcon name="database" :size="16" />
        </div>
        <p class="summary-value">{{ volumesTotal }}</p>
        <p class="summary-hint">persistent</p>
      </RouterLink>
    </div>

    <div class="activity-card">
      <div class="activity-card-header">
        <h2>Recent activity</h2>
        <RouterLink to="/containers">View all</RouterLink>
      </div>
      <ul class="activity-list">
        <li v-for="c in recentContainers" :key="c.Id" class="activity-row">
          <span class="badge" :class="stateBadgeClass(c.State)">{{ c.State }}</span>
          <span class="activity-row-name">{{ c.Names?.[0]?.replace(/^\//, '') ?? c.Id.slice(0, 12) }}</span>
          <code>{{ c.Image }}</code>
          <span class="activity-row-status">{{ c.Status }}</span>
        </li>
        <li v-if="!recentContainers.length" class="table-empty">No containers found.</li>
      </ul>
    </div>
  </div>
</template>

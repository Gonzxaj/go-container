import { apiClient, API_URL } from './client'
import { useAuthStore } from '../stores/auth'

function list(resource, page = 1, pageSize = 20) {
  return apiClient
    .get(`/docker/${resource}`, { params: { page, page_size: pageSize } })
    .then((res) => res.data)
}

function inspect(resource, id) {
  return apiClient.get(`/docker/${resource}/${id}`).then((res) => res.data)
}

function remove(resource, id, { force = false } = {}) {
  return apiClient.delete(`/docker/${resource}/${id}`, { params: force ? { force: true } : {} })
}

// Containers
export const listContainers = (page, pageSize) => list('containers', page, pageSize)
export const inspectContainer = (id) => inspect('containers', id)
export const containerStats = (id) =>
  apiClient.get(`/docker/containers/${id}/stats`).then((res) => res.data)
export const createContainer = (data) =>
  apiClient.post('/docker/containers', data).then((res) => res.data)
export const startContainer = (id) => apiClient.post(`/docker/containers/${id}/start`)
export const stopContainer = (id) => apiClient.post(`/docker/containers/${id}/stop`)
export const restartContainer = (id) => apiClient.post(`/docker/containers/${id}/restart`)
export const updateContainer = (id, data) =>
  apiClient.post(`/docker/containers/${id}/update`, data).then((res) => res.data)
export const deleteContainer = (id, opts) => remove('containers', id, opts)

export function containerShellUrl(id, cmd = '/bin/sh') {
  const auth = useAuthStore()
  const wsBase = API_URL.replace(/^http/, 'ws')
  const params = new URLSearchParams({ token: auth.token, cmd })
  return `${wsBase}/docker/containers/${id}/shell?${params.toString()}`
}

export const containerLogs = (id, { tail = 200, timestamps = false } = {}) =>
  apiClient
    .get(`/docker/containers/${id}/logs`, { params: { tail, timestamps } })
    .then((res) => res.data)

export function containerLogsUrl(id, { tail = 200 } = {}) {
  const auth = useAuthStore()
  const wsBase = API_URL.replace(/^http/, 'ws')
  const params = new URLSearchParams({ token: auth.token, tail })
  return `${wsBase}/docker/containers/${id}/logs/live?${params.toString()}`
}

export function resizeExec(execId, cols, rows) {
  return apiClient.post(`/docker/exec/${execId}/resize`, null, {
    params: { w: cols, h: rows },
  })
}

// Images
export const listImages = (page, pageSize) => list('images', page, pageSize)
export const inspectImage = (id) => inspect('images', id)
export const deleteImage = (id, opts) => remove('images', id, opts)

// Networks
export const listNetworks = (page, pageSize) => list('networks', page, pageSize)
export const inspectNetwork = (id) => inspect('networks', id)
export const createNetwork = (data) =>
  apiClient.post('/docker/networks', data).then((res) => res.data)
export const deleteNetwork = (id, opts) => remove('networks', id, opts)

// Volumes
export const listVolumes = (page, pageSize) => list('volumes', page, pageSize)
export const inspectVolume = (id) => inspect('volumes', id)
export const createVolume = (data) =>
  apiClient.post('/docker/volumes', data).then((res) => res.data)
export const deleteVolume = (id, opts) => remove('volumes', id, opts)

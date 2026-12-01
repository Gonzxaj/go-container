import { apiClient } from './client'

export const listStacks = (page = 1, pageSize = 100) =>
  apiClient.get('/stacks', { params: { page, page_size: pageSize } }).then((res) => res.data)

export const getStack = (name) => apiClient.get(`/stacks/${name}`).then((res) => res.data)

export const createStack = (data) => apiClient.post('/stacks', data).then((res) => res.data)

export const updateStack = (name, data) => apiClient.put(`/stacks/${name}`, data).then((res) => res.data)

export const startStack = (name) => apiClient.post(`/stacks/${name}/start`).then((res) => res.data)

export const stopStack = (name) => apiClient.post(`/stacks/${name}/stop`).then((res) => res.data)

export const pullStack = (name) => apiClient.post(`/stacks/${name}/pull`).then((res) => res.data)

export const forceDeployStack = (name) => apiClient.post(`/stacks/${name}/force-deploy`).then((res) => res.data)

export const deleteStack = (name, removeVolumes = false) =>
  apiClient.delete(`/stacks/${name}`, { params: { remove_volumes: removeVolumes } })

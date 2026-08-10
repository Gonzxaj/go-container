import { apiClient } from './client'

export function listUsers(page = 1, pageSize = 20) {
  return apiClient
    .get('/users', { params: { page, page_size: pageSize } })
    .then((res) => res.data)
}

export function createUser(data) {
  return apiClient.post('/users', data).then((res) => res.data)
}

export function updateUser(id, data) {
  return apiClient.patch(`/users/${id}`, data).then((res) => res.data)
}

export function deleteUser(id) {
  return apiClient.delete(`/users/${id}`)
}

export function deactivateUser(id) {
  return apiClient.patch(`/users/${id}/deactivate`)
}

import { apiClient } from './client'

export function login(credentials) {
  return apiClient.post('/auth/login', credentials).then((res) => res.data)
}

export function register(data) {
  return apiClient.post('/auth/register', data).then((res) => res.data)
}

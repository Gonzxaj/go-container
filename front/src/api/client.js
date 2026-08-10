import axios from 'axios'

import { useAuthStore } from '../stores/auth'

export const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:9000'

export const apiClient = axios.create({
  baseURL: API_URL,
})

apiClient.interceptors.request.use((config) => {
  const auth = useAuthStore()
  if (auth.token) {
    config.headers.Authorization = `Bearer ${auth.token}`
  }
  return config
})

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      const auth = useAuthStore()
      auth.logout()
    }
    return Promise.reject(error)
  },
)

export function apiErrorMessage(error) {
  return error.response?.data?.error || error.message || 'Unknown error'
}

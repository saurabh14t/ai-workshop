import apiClient from './client'

export const adminApi = {
  login: async (password: string): Promise<{ success: boolean; token?: string }> => {
    const response = await apiClient.post('/admin/login', { password })
    return response.data
  },

  verify: async (token: string): Promise<{ valid: boolean }> => {
    const response = await apiClient.post('/admin/verify', { token })
    return response.data
  },
}


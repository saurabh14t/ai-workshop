import apiClient from './client'
import { Speaker } from '../types'

export const speakersApi = {
  getAll: async (): Promise<Speaker[]> => {
    const response = await apiClient.get('/speakers')
    return response.data
  },

  getById: async (id: string): Promise<Speaker> => {
    const response = await apiClient.get(`/speakers/${id}`)
    return response.data
  },

  create: async (speaker: Omit<Speaker, 'id'>): Promise<Speaker> => {
    const response = await apiClient.post('/admin/speakers', speaker)
    return response.data
  },

  update: async (id: string, speaker: Partial<Speaker>): Promise<Speaker> => {
    const response = await apiClient.put(`/admin/speakers/${id}`, speaker)
    return response.data
  },

  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/admin/speakers/${id}`)
  },
}


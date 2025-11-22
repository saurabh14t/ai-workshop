import apiClient from './client'
import { Session, SessionWithSpeakers } from '../types'

export const sessionsApi = {
  getAll: async (): Promise<SessionWithSpeakers[]> => {
    const response = await apiClient.get('/sessions')
    return response.data
  },

  getById: async (id: string): Promise<SessionWithSpeakers> => {
    const response = await apiClient.get(`/sessions/${id}`)
    return response.data
  },

  create: async (session: Omit<Session, 'id'>): Promise<Session> => {
    const response = await apiClient.post('/admin/sessions', session)
    return response.data
  },

  update: async (id: string, session: Partial<Session>): Promise<Session> => {
    const response = await apiClient.put(`/admin/sessions/${id}`, session)
    return response.data
  },

  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/admin/sessions/${id}`)
  },
}


import apiClient from './client'
import { Attendee, DesignationStats } from '../types'

export const attendeesApi = {
  getAll: async (): Promise<Attendee[]> => {
    const response = await apiClient.get('/admin/attendees')
    return response.data
  },

  register: async (attendee: Omit<Attendee, 'id'>): Promise<Attendee> => {
    const response = await apiClient.post('/attendees', attendee)
    return response.data
  },

  getCount: async (): Promise<number> => {
    const response = await apiClient.get('/attendees/count')
    return response.data.count
  },

  getStats: async (): Promise<DesignationStats[]> => {
    const response = await apiClient.get('/admin/attendees/stats')
    return response.data
  },

  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/admin/attendees/${id}`)
  },
}


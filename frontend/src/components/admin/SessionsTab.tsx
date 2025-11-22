import { useEffect, useState } from 'react'
import { sessionsApi, speakersApi } from '../../api'
import { Session, Speaker } from '../../types'

function SessionsTab() {
  const [sessions, setSessions] = useState<Session[]>([])
  const [speakers, setSpeakers] = useState<Speaker[]>([])
  const [loading, setLoading] = useState(true)
  const [showForm, setShowForm] = useState(false)
  const [editingSession, setEditingSession] = useState<Session | null>(null)
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    time: '',
    speakerIds: [] as string[],
  })

  useEffect(() => {
    Promise.all([fetchSessions(), fetchSpeakers()]).finally(() => setLoading(false))
  }, [])

  const fetchSessions = async () => {
    try {
      const data = await sessionsApi.getAll()
      setSessions(data)
    } catch (error) {
      console.error('Failed to fetch sessions:', error)
    }
  }

  const fetchSpeakers = async () => {
    try {
      const data = await speakersApi.getAll()
      setSpeakers(data)
    } catch (error) {
      console.error('Failed to fetch speakers:', error)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      if (editingSession) {
        await sessionsApi.update(editingSession.id!, formData)
      } else {
        await sessionsApi.create(formData)
      }
      await fetchSessions()
      resetForm()
    } catch (error) {
      alert('Failed to save session')
    }
  }

  const handleEdit = (session: Session) => {
    setEditingSession(session)
    setFormData({
      title: session.title,
      description: session.description,
      time: session.time,
      speakerIds: session.speakerIds || [],
    })
    setShowForm(true)
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Are you sure you want to delete this session?')) return

    try {
      await sessionsApi.delete(id)
      await fetchSessions()
    } catch (error) {
      alert('Failed to delete session')
    }
  }

  const toggleSpeaker = (speakerId: string) => {
    setFormData({
      ...formData,
      speakerIds: formData.speakerIds.includes(speakerId)
        ? formData.speakerIds.filter((id) => id !== speakerId)
        : [...formData.speakerIds, speakerId],
    })
  }

  const resetForm = () => {
    setFormData({ title: '', description: '', time: '', speakerIds: [] })
    setEditingSession(null)
    setShowForm(false)
  }

  if (loading) {
    return <div className="text-center py-8">Loading sessions...</div>
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-2xl font-bold text-gray-900">Sessions ({sessions.length})</h2>
        <button
          onClick={() => setShowForm(true)}
          className="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 smooth-transition"
        >
          Add Session
        </button>
      </div>

      {showForm && (
        <div className="mb-6 bg-gray-50 p-6 rounded-lg">
          <h3 className="text-lg font-semibold mb-4">
            {editingSession ? 'Edit Session' : 'Add New Session'}
          </h3>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Title *</label>
              <input
                type="text"
                required
                value={formData.title}
                onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Description *</label>
              <textarea
                required
                value={formData.description}
                onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                rows={3}
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Time *</label>
              <input
                type="text"
                required
                value={formData.time}
                onChange={(e) => setFormData({ ...formData, time: e.target.value })}
                placeholder="e.g., 10:00 AM - 11:00 AM"
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Speakers</label>
              <div className="space-y-2 max-h-40 overflow-y-auto border border-gray-300 rounded-lg p-3">
                {speakers.length === 0 ? (
                  <p className="text-sm text-gray-500">No speakers available. Add speakers first.</p>
                ) : (
                  speakers.map((speaker) => (
                    <label key={speaker.id} className="flex items-center gap-2 cursor-pointer">
                      <input
                        type="checkbox"
                        checked={formData.speakerIds.includes(speaker.id!)}
                        onChange={() => toggleSpeaker(speaker.id!)}
                        className="rounded"
                      />
                      <span className="text-sm">{speaker.name}</span>
                    </label>
                  ))
                )}
              </div>
            </div>
            <div className="flex gap-2">
              <button
                type="submit"
                className="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700"
              >
                {editingSession ? 'Update' : 'Create'}
              </button>
              <button
                type="button"
                onClick={resetForm}
                className="bg-gray-300 text-gray-700 px-4 py-2 rounded-lg hover:bg-gray-400"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}

      {sessions.length === 0 ? (
        <div className="text-center py-12 text-gray-500">No sessions added yet.</div>
      ) : (
        <div className="space-y-4">
          {sessions.map((session) => (
            <div key={session.id} className="bg-gray-50 rounded-lg p-6 border border-gray-200">
              <div className="flex justify-between items-start mb-2">
                <div>
                  <h3 className="text-xl font-bold text-gray-900">{session.title}</h3>
                  <p className="text-sm text-blue-600 font-semibold mt-1">{session.time}</p>
                </div>
                <div className="flex gap-2">
                  <button
                    onClick={() => handleEdit(session)}
                    className="bg-blue-600 text-white px-3 py-1 rounded text-sm hover:bg-blue-700"
                  >
                    Edit
                  </button>
                  <button
                    onClick={() => handleDelete(session.id!)}
                    className="bg-red-600 text-white px-3 py-1 rounded text-sm hover:bg-red-700"
                  >
                    Delete
                  </button>
                </div>
              </div>
              <p className="text-gray-600 mb-3">{session.description}</p>
              {session.speakerIds && session.speakerIds.length > 0 && (
                <div className="text-sm text-gray-500">
                  Speakers: {session.speakerIds.length} selected
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

export default SessionsTab


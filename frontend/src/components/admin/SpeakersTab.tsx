import { useEffect, useState } from 'react'
import { speakersApi } from '../../api/speakers'
import { Speaker } from '../../types'

function SpeakersTab() {
  const [speakers, setSpeakers] = useState<Speaker[]>([])
  const [loading, setLoading] = useState(true)
  const [showForm, setShowForm] = useState(false)
  const [editingSpeaker, setEditingSpeaker] = useState<Speaker | null>(null)
  const [formData, setFormData] = useState({
    name: '',
    bio: '',
    imageUrl: '',
    linkedinUrl: '',
  })

  useEffect(() => {
    fetchSpeakers()
  }, [])

  const fetchSpeakers = async () => {
    try {
      const data = await speakersApi.getAll()
      setSpeakers(data)
    } catch (error) {
      console.error('Failed to fetch speakers:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      if (editingSpeaker) {
        await speakersApi.update(editingSpeaker.id!, formData)
      } else {
        await speakersApi.create(formData)
      }
      await fetchSpeakers()
      resetForm()
    } catch (error) {
      alert('Failed to save speaker')
    }
  }

  const handleEdit = (speaker: Speaker) => {
    setEditingSpeaker(speaker)
    setFormData({
      name: speaker.name,
      bio: speaker.bio,
      imageUrl: speaker.imageUrl || '',
      linkedinUrl: speaker.linkedinUrl || '',
    })
    setShowForm(true)
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Are you sure you want to delete this speaker?')) return

    try {
      await speakersApi.delete(id)
      await fetchSpeakers()
    } catch (error) {
      alert('Failed to delete speaker')
    }
  }

  const resetForm = () => {
    setFormData({ name: '', bio: '', imageUrl: '', linkedinUrl: '' })
    setEditingSpeaker(null)
    setShowForm(false)
  }

  if (loading) {
    return <div className="text-center py-8">Loading speakers...</div>
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-2xl font-bold text-gray-900">Speakers ({speakers.length})</h2>
        <button
          onClick={() => setShowForm(true)}
          className="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 smooth-transition"
        >
          Add Speaker
        </button>
      </div>

      {showForm && (
        <div className="mb-6 bg-gray-50 p-6 rounded-lg">
          <h3 className="text-lg font-semibold mb-4">
            {editingSpeaker ? 'Edit Speaker' : 'Add New Speaker'}
          </h3>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Name *</label>
              <input
                type="text"
                required
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Bio *</label>
              <textarea
                required
                value={formData.bio}
                onChange={(e) => setFormData({ ...formData, bio: e.target.value })}
                rows={3}
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Image URL</label>
              <input
                type="url"
                value={formData.imageUrl}
                onChange={(e) => setFormData({ ...formData, imageUrl: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">LinkedIn URL</label>
              <input
                type="url"
                value={formData.linkedinUrl}
                onChange={(e) => setFormData({ ...formData, linkedinUrl: e.target.value })}
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div className="flex gap-2">
              <button
                type="submit"
                className="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700"
              >
                {editingSpeaker ? 'Update' : 'Create'}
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

      {speakers.length === 0 ? (
        <div className="text-center py-12 text-gray-500">No speakers added yet.</div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {speakers.map((speaker) => (
            <div key={speaker.id} className="bg-gray-50 rounded-lg p-6 border border-gray-200">
              {speaker.imageUrl && (
                <img
                  src={speaker.imageUrl}
                  alt={speaker.name}
                  className="w-20 h-20 rounded-full object-cover mx-auto mb-4"
                />
              )}
              <h3 className="text-xl font-bold text-gray-900 mb-2">{speaker.name}</h3>
              <p className="text-gray-600 text-sm mb-4">{speaker.bio}</p>
              {speaker.linkedinUrl && (
                <a
                  href={speaker.linkedinUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-blue-600 text-sm hover:underline mb-4 inline-block"
                >
                  LinkedIn →
                </a>
              )}
              <div className="flex gap-2 mt-4">
                <button
                  onClick={() => handleEdit(speaker)}
                  className="flex-1 bg-blue-600 text-white px-3 py-2 rounded text-sm hover:bg-blue-700"
                >
                  Edit
                </button>
                <button
                  onClick={() => handleDelete(speaker.id!)}
                  className="flex-1 bg-red-600 text-white px-3 py-2 rounded text-sm hover:bg-red-700"
                >
                  Delete
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

export default SpeakersTab


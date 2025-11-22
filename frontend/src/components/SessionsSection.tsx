import { useEffect, useState } from 'react'
import { sessionsApi } from '../api/sessions'
import { SessionWithSpeakers } from '../types'

function SessionsSection() {
  const [sessions, setSessions] = useState<SessionWithSpeakers[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const fetchSessions = async () => {
      try {
        const data = await sessionsApi.getAll()
        setSessions(data)
      } catch (error) {
        console.error('Failed to fetch sessions:', error)
      } finally {
        setLoading(false)
      }
    }
    fetchSessions()
  }, [])

  if (loading) {
    return (
      <section id="sessions" className="py-20 bg-white">
        <div className="container mx-auto px-4">
          <div className="text-center">Loading sessions...</div>
        </div>
      </section>
    )
  }

  return (
    <section id="sessions" className="py-20 bg-white">
      <div className="container mx-auto px-4">
        <div className="text-center mb-16">
          <h2 className="text-4xl md:text-5xl font-bold text-gray-900 mb-4">
            Sessions & Speakers
          </h2>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            Explore our curated lineup of AI experts and their insightful sessions
          </p>
        </div>

        {sessions.length === 0 ? (
          <div className="text-center py-12">
            <p className="text-gray-500 text-lg">No sessions available yet. Check back soon!</p>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
            {sessions.map((session) => (
              <div
                key={session.id}
                className="bg-white rounded-xl p-6 card-shadow border border-gray-100 hover:border-blue-200 smooth-transition"
              >
                <div className="mb-4">
                  <span className="text-sm font-semibold text-blue-600 bg-blue-50 px-3 py-1 rounded-full">
                    {session.time}
                  </span>
                </div>
                <h3 className="text-2xl font-bold text-gray-900 mb-3">{session.title}</h3>
                <p className="text-gray-600 mb-6">{session.description}</p>
                
                {session.speakers && session.speakers.length > 0 && (
                  <div className="border-t pt-4">
                    <h4 className="text-sm font-semibold text-gray-500 mb-3 uppercase tracking-wide">
                      Speakers
                    </h4>
                    <div className="space-y-3">
                      {session.speakers.map((speaker) => (
                        <div key={speaker.id} className="flex items-center gap-3">
                          {speaker.imageUrl && (
                            <img
                              src={speaker.imageUrl}
                              alt={speaker.name}
                              className="w-12 h-12 rounded-full object-cover"
                            />
                          )}
                          <div className="flex-1">
                            <p className="font-semibold text-gray-900">{speaker.name}</p>
                            {speaker.linkedinUrl && (
                              <a
                                href={speaker.linkedinUrl}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="text-sm text-blue-600 hover:underline"
                              >
                                LinkedIn →
                              </a>
                            )}
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </section>
  )
}

export default SessionsSection


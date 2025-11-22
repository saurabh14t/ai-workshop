import { useState } from 'react'
import AttendeesTab from './AttendeesTab'
import SpeakersTab from './SpeakersTab'
import SessionsTab from './SessionsTab'
import AnalyticsTab from './AnalyticsTab'

interface AdminDashboardProps {
  onLogout: () => void
}

type Tab = 'attendees' | 'speakers' | 'sessions' | 'analytics'

function AdminDashboard({ onLogout }: AdminDashboardProps) {
  const [activeTab, setActiveTab] = useState<Tab>('attendees')

  const tabs: { id: Tab; label: string }[] = [
    { id: 'attendees', label: 'Attendees' },
    { id: 'speakers', label: 'Speakers' },
    { id: 'sessions', label: 'Sessions' },
    { id: 'analytics', label: 'Analytics' },
  ]

  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-white shadow-lg">
        <div className="container mx-auto px-4">
          <div className="flex justify-between items-center py-4">
            <h1 className="text-2xl font-bold text-gray-900">Admin Dashboard</h1>
            <button
              onClick={onLogout}
              className="bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700 smooth-transition"
            >
              Logout
            </button>
          </div>
        </div>
      </nav>

      <div className="container mx-auto px-4 py-8">
        <div className="bg-white rounded-lg shadow-md mb-6">
          <div className="border-b border-gray-200">
            <nav className="flex -mb-px">
              {tabs.map((tab) => (
                <button
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id)}
                  className={`px-6 py-4 font-semibold text-sm border-b-2 smooth-transition ${
                    activeTab === tab.id
                      ? 'border-blue-600 text-blue-600'
                      : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                  }`}
                >
                  {tab.label}
                </button>
              ))}
            </nav>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow-md p-6">
          {activeTab === 'attendees' && <AttendeesTab />}
          {activeTab === 'speakers' && <SpeakersTab />}
          {activeTab === 'sessions' && <SessionsTab />}
          {activeTab === 'analytics' && <AnalyticsTab />}
        </div>
      </div>
    </div>
  )
}

export default AdminDashboard


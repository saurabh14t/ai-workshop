import Hero from '../components/Hero'
import SessionsSection from '../components/SessionsSection'
import RegistrationSection from '../components/RegistrationSection'
import LocationSection from '../components/LocationSection'
import Footer from '../components/Footer'

function Home() {
  return (
    <div className="min-h-screen">
      <Hero />
      <SessionsSection />
      <RegistrationSection />
      <LocationSection />
      <Footer />
    </div>
  )
}

export default Home


function Hero() {
  return (
    <section className="gradient-bg text-white py-20 md:py-32 relative overflow-hidden">
      <div className="absolute inset-0 bg-black opacity-10"></div>
      <div className="container mx-auto px-4 relative z-10">
        <div className="max-w-4xl mx-auto text-center animate-fade-in">
          <h1 className="text-5xl md:text-7xl font-bold mb-6 animate-slide-up">
            AppDirect India
          </h1>
          <h2 className="text-3xl md:text-5xl font-semibold mb-8 animate-slide-up">
            AI Workshop 2024
          </h2>
          <p className="text-xl md:text-2xl mb-12 text-gray-100 animate-slide-up">
            Join us for an exciting day of AI innovation, expert sessions, and networking
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center animate-slide-up">
            <a
              href="#sessions"
              className="bg-white text-blue-600 px-8 py-4 rounded-lg font-semibold text-lg hover:bg-gray-100 smooth-transition transform hover:scale-105 shadow-lg"
            >
              View Sessions
            </a>
            <a
              href="#register"
              className="bg-transparent border-2 border-white text-white px-8 py-4 rounded-lg font-semibold text-lg hover:bg-white hover:text-blue-600 smooth-transition transform hover:scale-105"
            >
              Register Now
            </a>
          </div>
        </div>
      </div>
      <div className="absolute bottom-0 left-0 right-0">
        <svg viewBox="0 0 1440 120" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M0 120L60 100C120 80 240 40 360 30C480 20 600 40 720 50C840 60 960 60 1080 50C1200 40 1320 20 1380 10L1440 0V120H1380C1320 120 1200 120 1080 120C960 120 840 120 720 120C600 120 480 120 360 120C240 120 120 120 60 120H0Z" fill="white"/>
        </svg>
      </div>
    </section>
  )
}

export default Hero


import { Link } from 'react-router-dom'

function Footer() {
  return (
    <footer className="bg-gray-900 text-white py-12">
      <div className="container mx-auto px-4">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-8 mb-8">
          <div>
            <h3 className="text-xl font-bold mb-4">AppDirect India</h3>
            <p className="text-gray-400">
              Empowering businesses through innovative cloud solutions and AI technology.
            </p>
          </div>
          <div>
            <h3 className="text-xl font-bold mb-4">Quick Links</h3>
            <ul className="space-y-2">
              <li>
                <a href="#sessions" className="text-gray-400 hover:text-white smooth-transition">
                  Sessions
                </a>
              </li>
              <li>
                <a href="#register" className="text-gray-400 hover:text-white smooth-transition">
                  Register
                </a>
              </li>
              <li>
                <a href="#location" className="text-gray-400 hover:text-white smooth-transition">
                  Location
                </a>
              </li>
            </ul>
          </div>
          <div>
            <h3 className="text-xl font-bold mb-4">Admin</h3>
            <Link
              to="/admin"
              className="text-gray-400 hover:text-white smooth-transition inline-block"
            >
              Admin Login →
            </Link>
          </div>
        </div>
        <div className="border-t border-gray-800 pt-8 text-center text-gray-400">
          <p>&copy; 2024 AppDirect India. All rights reserved.</p>
        </div>
      </div>
    </footer>
  )
}

export default Footer


import './App.css'
import { Link, Outlet, useNavigate } from 'react-router'
import { useEffect } from 'react'
import { setNavigator } from './navigation'
import { logout } from './requests'

function App() {
  const navigate = useNavigate()

  useEffect(() => {
    setNavigator(navigate)
    return () => setNavigator(null)
  }, [navigate])

  const performLogout = () => {
    logout()
      .then(() => navigate("/"))
  }

  return (
    <>
      <nav>
        <Link to="/frugalo/saving-phase">Ansparphase</Link>
        <Link to="/frugalo/retirement-phase">Rentenphase</Link>
        <div><button onClick={performLogout}>Logout</button></div>
      </nav>
      <Outlet />
    </>
  )
}

export default App

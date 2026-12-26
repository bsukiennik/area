import { Link, useNavigate } from 'react-router'
import { clearToken, getToken, isAdmin } from '../auth.ts'

function Header()
{
  const navigate = useNavigate()
  const loggedIn = getToken() !== null

  function logout() {
    clearToken()
    navigate('/login')
  }

  return (
    <header className="editor-bar">
      <h3>AREA</h3>
      <nav className="editor-buttons">
        <Link to="/workflows">Workflows</Link>
        <Link to="/services">Services</Link>
        {isAdmin() && <Link to="/admin">Admin</Link>}
        <button>Language</button>
        {loggedIn ? (
          <button onClick={logout}>Logout</button>
        ) : (
          <Link to="/login">Login</Link>
        )}
      </nav>
    </header>
  )
}

export default Header

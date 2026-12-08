import { Link } from 'react-router'

function Header()
{
  return (
    <header className="editor-bar">
      <h3>AREA</h3>
      <nav className="editor-buttons">
        <Link to="/workflows">Workflows</Link>
        <Link to="/services">Services</Link>
        <button>Langage</button>
        <Link to="/login">Logout</Link>
      </nav>
    </header>
  )
}

export default Header

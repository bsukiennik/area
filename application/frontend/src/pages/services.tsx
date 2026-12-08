import { Link } from 'react-router'
import Header from '../components/header.tsx'

function Services() {
  return (
    <div>
      <Header />
      <div className="services">
        <Link to="/editor">← Retour à l'éditeur</Link>
        <h1>Mes services</h1>
        <div className="service">
          <span>GitHub</span>
          <button>Se connecter</button>
        </div>
        <div className="service">
          <span>Discord</span>
          <button>Se connecter</button>
        </div>
      </div>
    </div>
  )
}

export default Services

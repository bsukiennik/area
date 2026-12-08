import { Link } from 'react-router'
import Header from '../components/header.tsx'

function Workflows() {
  return (
    <div>
      <Header />
      <main className="services">
        <Link to="/editor">← Retour à l'éditeur</Link>
        <h1>Mes workflows</h1>
        <div className="service">
          <span>Workflow n°1</span>
          <button>On</button>
        </div>
        <div className="service">
          <span>Workflow n°2</span>
          <button>Off</button>
        </div>
      </main>
    </div>
  )
}

export default Workflows

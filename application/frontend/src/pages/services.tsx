import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import Header from '../components/header.tsx'
import { API_URL, getToken } from '../auth.ts'

type Service = {
  id: number
  name: string
}

function Services() {
  const navigate = useNavigate()
  const [services, setServices] = useState<Service[]>([])
  const [error, setError] = useState<string | null>(null)
  const [connecting, setConnecting] = useState(false)

  useEffect(() => {
    const token = getToken()
    if (!token) {
      navigate('/login')
      return
    }

    fetch(`${API_URL}/services`, {
      headers: { Authorization: `Bearer ${token}` },
    })
      .then(async (response) => {
        if (!response.ok) throw new Error('Unable to load services')
        setServices((await response.json()) as Service[])
      })
      .catch((cause: unknown) => {
        setError(cause instanceof Error ? cause.message : 'Unable to load services')
      })
  }, [navigate])

  async function connectGitHub() {
    const token = getToken()
    if (!token) {
      navigate('/login')
      return
    }

    setConnecting(true)
    setError(null)

    try {
      const response = await fetch(`${API_URL}/providers/oauth/github`, {
        headers: { Authorization: `Bearer ${token}` },
        credentials: 'include',
      })
      const data = (await response.json().catch(() => null)) as
        | { url?: string; error?: string }
        | null
      if (!response.ok || !data?.url) {
        throw new Error(data?.error ?? 'Unable to start the GitHub connection')
      }
      window.location.assign(data.url)
    } catch (cause: unknown) {
      setError(cause instanceof Error ? cause.message : 'Unable to start the GitHub connection')
      setConnecting(false)
    }
  }

  return (
    <div>
      <Header />
      <main className="services">
        <Link to="/editor">← Retour à l'éditeur</Link>
        <h1>Mes services</h1>
        {error && <p className="auth-error">{error}</p>}
        {services.map((service) => (
          <div className="service" key={service.id}>
            <span>{service.name}</span>
            {service.name === 'GitHub' ? (
              <button type="button" onClick={connectGitHub} disabled={connecting}>
                {connecting ? 'Connecting…' : 'Se connecter'}
              </button>
            ) : (
              <button type="button" disabled>Se connecter</button>
            )}
          </div>
        ))}
      </main>
    </div>
  )
}

export default Services

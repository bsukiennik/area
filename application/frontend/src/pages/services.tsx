import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import Header from '../components/header.tsx'
import WebhookCreator from '../components/webhookCreator.tsx'
import { API_URL, getToken } from '../auth.ts'

type Service = {
  id: number
  name: string
}

type Connection = {
  service: string
  account_name: string
}

async function fetchConnections() {
  const response = await fetch(`${API_URL}/services/connections`, {
    headers: { Authorization: `Bearer ${getToken()}` },
  })
  if (!response.ok) throw new Error('Unable to load connections')
  return response.json()
}

function findLogin(connections: Connection[], service: string) {
  const found = connections.find((connection) => connection.service === service)
  if (found) return found.account_name
  return ''
}

function Services() {
  const navigate = useNavigate()
  const [services, setServices] = useState<Service[]>([])
  const [error, setError] = useState<string | null>(null)
  const [connecting, setConnecting] = useState(false)
  const [connections, setConnections] = useState<Connection[]>([])
  const githubLogin = findLogin(connections, 'GitHub')
  const googleLogin = findLogin(connections, 'Google')

  useEffect(() => {
    fetchConnections()
      .then(setConnections)
      .catch((cause: unknown) => {
        setError(cause instanceof Error ? cause.message : 'Unable to load connections')
      })
  }, [])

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

  async function connectService(provider: 'github' | 'google') {
    const token = getToken()
    if (!token) {
      navigate('/login')
      return
    }

    setConnecting(true)
    setError(null)

    try {
      const response = await fetch(`${API_URL}/providers/oauth/${provider}`, {
        headers: { Authorization: `Bearer ${token}` },
        credentials: 'include',
      })
      const data = (await response.json().catch(() => null)) as
        | { url?: string; error?: string }
        | null
      if (!response.ok || !data?.url) {
        throw new Error(data?.error ?? 'Unable to start the connection')
      }
      window.location.assign(data.url)
    } catch (cause: unknown) {
      setError(cause instanceof Error ? cause.message : 'Unable to start the connection')
      setConnecting(false)
    }
  }

  return (
    <div>
      <Header />
      <main className="services">
        <Link to="/editor">← Back to editor</Link>
        <h1>My services</h1>
        {error && <p className="auth-error">{error}</p>}
        {services.map((service) => (
          <div className="service" key={service.id}>
            <span>{service.name}</span>
            {service.name === 'GitHub' ? (
              <div className="service-actions">
                <button type="button" onClick={() => connectService('github')} disabled={connecting}>
                  {connecting ? 'Connecting…' : githubLogin ? 'Connected' : 'Connect'}
                </button>
                <span>{githubLogin}</span>
                <WebhookCreator githubLogin={githubLogin} />
              </div>
            ) : service.name === 'Google' ? (
              <div className="service-actions">
                <button type="button" onClick={() => connectService('google')} disabled={connecting}>
                  {connecting ? 'Connecting…' : googleLogin ? 'Connected' : 'Connect'}
                </button>
                <span>{googleLogin}</span>
              </div>
            ) : (
              <button type="button" disabled>Connect</button>
            )}
          </div>
        ))}
      </main>
    </div>
  )
}

export default Services

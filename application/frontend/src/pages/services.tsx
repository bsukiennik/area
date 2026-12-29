import { useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import Header from '../components/header.tsx'
import WebhookCreator from '../components/webhookCreator.tsx'
import DiscordSetup from '../components/discordSetup.tsx'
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
  return (await response.json()) as Connection[]
}

function findLogin(connections: Connection[], service: string) {
  return connections.find((connection) => connection.service === service)?.account_name ?? ''
}

function Services() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const [services, setServices] = useState<Service[]>([])
  const [error, setError] = useState<string | null>(null)
  const [connecting, setConnecting] = useState<'github' | 'discord' | null>(null)
  const [githubLogin, setGithubLogin] = useState('')
  const [discordLogin, setDiscordLogin] = useState('')

  // The Discord OAuth callback redirects back here with the account details,
  // and the bot-invite return is reported with source=discord-bot.
  const connectedAccount = params.get('source') === 'discord' ? params.get('login') : null
  const botAdded = params.get('source') === 'discord-bot'

  useEffect(() => {
    const token = getToken()
    if (!token) {
      navigate('/login')
      return
    }

    fetchConnections()
      .then((connections) => {
        setGithubLogin(findLogin(connections, 'GitHub'))
        setDiscordLogin(findLogin(connections, 'Discord'))
      })
      .catch((cause: unknown) => {
        setError(cause instanceof Error ? cause.message : 'Unable to load connections')
      })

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

  async function connect(provider: 'github' | 'discord') {
    const token = getToken()
    if (!token) {
      navigate('/login')
      return
    }

    setConnecting(provider)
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
        throw new Error(data?.error ?? `Unable to start the ${provider} connection`)
      }
      window.location.assign(data.url)
    } catch (cause: unknown) {
      setError(cause instanceof Error ? cause.message : `Unable to start the ${provider} connection`)
      setConnecting(null)
    }
  }

  return (
    <div>
      <Header />
      <main className="services">
        <Link to="/editor">← Back to editor</Link>
        <h1>My services</h1>
        {connectedAccount && (
          <p className="webhook-feedback">Discord account connected: <strong>{connectedAccount}</strong></p>
        )}
        {botAdded && (
          <p className="webhook-feedback">Bot added to your server. You can now add a channel in the Discord menu below.</p>
        )}
        {error && <p className="auth-error">{error}</p>}
        {services.map((service) => {
          if (service.name === 'GitHub') {
            return (
              <div className="service" key={service.id}>
                <span>{service.name}</span>
                <div className="service-actions">
                  <button type="button" onClick={() => void connect('github')} disabled={connecting !== null}>
                    {connecting === 'github' ? 'Connecting…' : githubLogin ? 'Connected' : 'Connect'}
                  </button>
                  <span>{githubLogin}</span>
                  <WebhookCreator githubLogin={githubLogin} />
                </div>
              </div>
            )
          }
          if (service.name === 'Discord') {
            return (
              <div className="service" key={service.id}>
                <span>{service.name}</span>
                <div className="service-actions">
                  <button type="button" onClick={() => void connect('discord')} disabled={connecting !== null}>
                    {connecting === 'discord' ? 'Connecting…' : discordLogin ? 'Connected' : 'Connect'}
                  </button>
                  <span>{discordLogin}</span>
                  <DiscordSetup discordLogin={discordLogin} />
                </div>
              </div>
            )
          }
          return (
            <div className="service" key={service.id}>
              <span>{service.name}</span>
              <button type="button" disabled>Connect</button>
            </div>
          )
        })}
      </main>
    </div>
  )
}

export default Services

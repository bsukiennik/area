import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import Header from '../components/header.tsx'
import { API_URL, getToken, isAdmin } from '../auth.ts'

type AdminUser = {
  id: number
  email: string
  role: string
  active: boolean
  created_at: string
  connections: number
  workflows: number
  connection_names?: string[]
}

type AdminService = {
  id: number
  name: string
  active: boolean
  created_at: string
  connections: number
  workflows: number
}

type AdminArea = {
  id: number
  name: string
  description: string | null
  trigger: string
  condition: string | null
  reaction: string | null
  reaction_false: string | null
  created_at: string
  executions_url?: string
}

type AuditRecord = {
  id: number
  actor_user_id: number
  actor_email: string
  action: string
  target_type: string
  target_id: number
  details: string | null
  created_at: string
}

async function adminFetch(path: string, options: RequestInit = {}): Promise<Response> {
  return fetch(`${API_URL}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${getToken()}`,
      ...options.headers,
    },
  })
}

function Admin() {
  const navigate = useNavigate()
  const [users, setUsers] = useState<AdminUser[]>([])
  const [services, setServices] = useState<AdminService[]>([])
  const [audit, setAudit] = useState<AuditRecord[]>([])
  const [areasByUser, setAreasByUser] = useState<Record<number, AdminArea[]>>({})
  const [selectedUser, setSelectedUser] = useState<number | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [message, setMessage] = useState<string | null>(null)

  const load = useCallback(async () => {
    try {
      const [usersRes, servicesRes, auditRes] = await Promise.all([
        adminFetch('/admin/users'),
        adminFetch('/admin/services'),
        adminFetch('/admin/audit'),
      ])
      if (usersRes.status === 403 || servicesRes.status === 403) {
        navigate('/login')
        return
      }
      if (!usersRes.ok || !servicesRes.ok || !auditRes.ok) {
        throw new Error('Unable to load administration data')
      }
      setUsers((await usersRes.json()) as AdminUser[])
      setServices((await servicesRes.json()) as AdminService[])
      setAudit((await auditRes.json()) as AuditRecord[])
    } catch (cause: unknown) {
      setError(cause instanceof Error ? cause.message : 'Unable to load administration data')
    }
  }, [navigate])

  useEffect(() => {
    if (!getToken()) {
      navigate('/login')
      return
    }
    if (!isAdmin()) {
      navigate('/workflows')
      return
    }
    void load()
  }, [navigate, load])

  async function toggleUser(user: AdminUser) {
    setError(null)
    setMessage(null)
    const response = await adminFetch(`/admin/users/${user.id}`, {
      method: 'PATCH',
      body: JSON.stringify({ active: !user.active }),
    })
    if (!response.ok) {
      const data = (await response.json().catch(() => null)) as { error?: string } | null
      setError(data?.error ?? 'Unable to update user')
      return
    }
    setMessage(`${user.email} ${user.active ? 'disabled' : 'enabled'}`)
    await load()
  }

  async function toggleService(service: AdminService) {
    setError(null)
    setMessage(null)
    const response = await adminFetch(`/admin/services/${service.id}`, {
      method: 'PATCH',
      body: JSON.stringify({ active: !service.active }),
    })
    if (!response.ok) {
      const data = (await response.json().catch(() => null)) as { error?: string } | null
      setError(data?.error ?? 'Unable to update service')
      return
    }
    setMessage(`${service.name} ${service.active ? 'disabled' : 'enabled'}`)
    await load()
  }

  async function inspectAreas(userID: number) {
    setError(null)
    if (selectedUser === userID) {
      setSelectedUser(null)
      return
    }
    const response = await adminFetch(`/admin/users/${userID}/areas`)
    if (!response.ok) {
      setError('Unable to load user AREA')
      return
    }
    const areas = (await response.json()) as AdminArea[]
    setAreasByUser((current) => ({ ...current, [userID]: areas }))
    setSelectedUser(userID)
  }

  return (
    <div>
      <Header />
      <main className="services">
        <Link to="/editor">← Back to editor</Link>
        <h1>Administration</h1>
        {error && <p className="auth-error">{error}</p>}
        {message && <p className="webhook-feedback">{message}</p>}

        <h2>Users</h2>
        {users.map((user) => (
          <div className="service" key={user.id}>
            <div className="workflow-info">
              <span>{user.email}</span>
              <div className="workflow-details">
                <span>Role: {user.role}</span>
                <span>Status: {user.active ? 'Active' : 'Disabled'}</span>
                <span>Connections: {user.connections}</span>
                <span>Areas: {user.workflows}</span>
              </div>
              {selectedUser === user.id && (
                <div className="workflow-details">
                  {(areasByUser[user.id] ?? []).length === 0 ? (
                    <span>No AREA configured.</span>
                  ) : (
                    (areasByUser[user.id] ?? []).map((area) => (
                      <span key={area.id}>
                        {area.name}: {area.trigger || '—'}
                        {area.condition ? ` → ${area.condition}` : ''}
                        {area.reaction ? ` → ${area.reaction}` : ''}
                        {area.executions_url && (
                          <>
                            {' · '}
                            <a href={area.executions_url}>Execution records</a>
                          </>
                        )}
                      </span>
                    ))
                  )}
                </div>
              )}
            </div>
            <div className="service-actions">
              <button type="button" onClick={() => void inspectAreas(user.id)}>
                {selectedUser === user.id ? 'Hide AREA' : 'Inspect AREA'}
              </button>
              <button type="button" onClick={() => void toggleUser(user)}>
                {user.active ? 'Disable' : 'Enable'}
              </button>
            </div>
          </div>
        ))}

        <h2>Services</h2>
        {services.map((service) => (
          <div className="service" key={service.id}>
            <div className="workflow-info">
              <span>{service.name}</span>
              <div className="workflow-details">
                <span>Status: {service.active ? 'Active' : 'Disabled'}</span>
                <span>Connections: {service.connections}</span>
                <span>Areas: {service.workflows}</span>
              </div>
            </div>
            <div className="service-actions">
              <button type="button" onClick={() => void toggleService(service)}>
                {service.active ? 'Disable' : 'Enable'}
              </button>
            </div>
          </div>
        ))}

        <h2>Audit log</h2>
        {audit.length === 0 ? (
          <p>No administrative changes recorded.</p>
        ) : (
          audit.map((entry) => (
            <div className="service" key={entry.id}>
              <div className="workflow-info">
                <span>{entry.action}</span>
                <div className="workflow-details">
                  <span>Actor: {entry.actor_email}</span>
                  <span>Target: {entry.target_type} #{entry.target_id}</span>
                  <span>Time: {new Date(entry.created_at).toLocaleString()}</span>
                  {entry.details && <span>{entry.details}</span>}
                </div>
              </div>
            </div>
          ))
        )}
      </main>
    </div>
  )
}

export default Admin

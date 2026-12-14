import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import Header from '../components/header.tsx'
import { API_URL, getToken } from '../auth.ts'

type Workflow = {
  id: number
  name: string
  description: string | null
  trigger: string
  condition: string | null
  reaction: string | null
  reaction_false: string | null
}

function Workflows() {
  const navigate = useNavigate()
  const [workflows, setWorkflows] = useState<Workflow[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const token = getToken()
    if (!token) {
      navigate('/login')
      return
    }

    fetch(`${API_URL}/workflows`, {
      headers: { Authorization: `Bearer ${token}` },
    })
      .then(async (response) => {
        if (!response.ok) throw new Error('Unable to load workflows')
        return (await response.json()) as Workflow[]
      })
      .then((data) => setWorkflows(data))
      .catch((cause: unknown) => {
        setError(cause instanceof Error ? cause.message : 'Unable to load workflows')
      })
      .finally(() => setLoading(false))
  }, [navigate])

  return (
    <div>
      <Header />
      <main className="services">
        <Link to="/editor">← Back to editor</Link>
        <h1>My workflows</h1>
        {error && <p className="auth-error">{error}</p>}
        {loading && <p>Loading…</p>}
        {!loading && workflows.length === 0 && <p>No workflows yet.</p>}
        {workflows.map((workflow) => (
          <div className="service" key={workflow.id}>
            <div className="workflow-info">
              <span>
                {workflow.name}
                {workflow.description && ` — ${workflow.description}`}
              </span>
              <div className="workflow-details">
                <span>Trigger: {workflow.trigger || '—'}</span>
                {workflow.condition && <span>Condition: {workflow.condition}</span>}
                <span>Reaction: {workflow.reaction || '—'}</span>
                {workflow.reaction_false && (
                  <span>Reaction (false): {workflow.reaction_false}</span>
                )}
              </div>
            </div>
            <button
              type="button"
              disabled
              title="Disabling workflows is not available yet"
            >
              On
            </button>
          </div>
        ))}
      </main>
    </div>
  )
}

export default Workflows

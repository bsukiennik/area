import { useEffect, useState, type FormEvent } from 'react'
import { API_URL, getToken } from '../auth.ts'

// The action field is a free-form string so any event supported by the
// backend (for example "pull_request", "push", or new ones later) can be
// entered without changing the frontend.
const DEFAULT_EVENTS = '"pull_request"'

const OWNER_PATTERN = /^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$/
const REPO_PATTERN = /^[A-Za-z0-9_.][A-Za-z0-9_.-]{0,99}$/

type Feedback = {
  title: string
  message: string
  details: string[]
  error: boolean
}

// GitHub/backend errors often arrive as "Validation Failed; field: reason; ...".
// Splitting them makes the actual cause visible instead of the generic header.
function splitErrorMessage(message: string): { message: string; details: string[] } {
  const parts = message.split(';').map((part) => part.trim()).filter((part) => part.length > 0)
  return { message: parts[0] ?? message, details: parts.slice(1) }
}

function errorTitle(status: number, reauthorize: boolean | undefined): string {
  if (reauthorize || status === 401) return 'GitHub connection needs attention'
  if (status === 403) return 'Missing GitHub permissions'
  if (status === 404) return 'Repository or connection not found'
  if (status === 409) return 'Webhook already exists'
  if (status === 400 || status === 422) return 'Validation failed'
  if (status === 502) return 'GitHub request failed'
  return 'Webhook creation failed'
}

type WebhookCreatorProps = {
  githubLogin: string
}

// Accepts both '"pull_request", "push"' and 'pull_request, push'.
function parseEvents(input: string): string[] {
  const events = input
    .split(',')
    .map((part) => part.trim().replace(/^["']|["']$/g, '').trim())
    .filter((event) => event.length > 0)
  return [...new Set(events)]
}

function WebhookCreator({ githubLogin }: WebhookCreatorProps) {
  const [open, setOpen] = useState(false)
  const [owner, setOwner] = useState(githubLogin)
  const [repo, setRepo] = useState('')
  const [events, setEvents] = useState(DEFAULT_EVENTS)
  const [creating, setCreating] = useState(false)
  const [validationError, setValidationError] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  // The connection is loaded asynchronously by the services page. Keep the
  // owner field in sync without overwriting a value the user has edited.
  useEffect(() => {
    if (githubLogin) setOwner((current) => current || githubLogin)
  }, [githubLogin])

  async function createWebhook(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setValidationError(null)
    setFeedback(null)

    const trimmedOwner = owner.trim()
    const trimmedRepo = repo.trim()
    const parsedEvents = parseEvents(events)
    if (!trimmedOwner || !trimmedRepo || parsedEvents.length === 0) {
      setValidationError('Repository owner, name and at least one action are required.')
      return
    }
    if (!OWNER_PATTERN.test(trimmedOwner)) {
      setValidationError('Enter a valid GitHub account name.')
      return
    }
    if (!REPO_PATTERN.test(trimmedRepo) || trimmedRepo.includes('..') || trimmedRepo.replace(/\./g, '') === '') {
      setValidationError('Enter a valid GitHub repository name.')
      return
    }

    const token = getToken()
    if (!token) {
      setFeedback({
        title: 'Not authenticated',
        message: 'Please log in again.',
        details: [],
        error: true,
      })
      return
    }

    setCreating(true)
    try {
      const response = await fetch(`${API_URL}/services/github/webhooks`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
          owner: trimmedOwner,
          repo: trimmedRepo,
          events: parsedEvents,
        }),
      })
      const data = (await response.json().catch(() => null)) as
        | { error?: string; webhook_id?: number; reauthorize?: boolean }
        | null

      if (!response.ok) {
        const rawMessage = data?.reauthorize
          ? 'GitHub needs to be reconnected before creating a webhook.'
          : (data?.error ?? 'Unable to create the webhook.')
        const parsed = splitErrorMessage(rawMessage)
        setFeedback({
          title: errorTitle(response.status, data?.reauthorize),
          message: parsed.message,
          details: [`HTTP ${response.status}`, ...parsed.details],
          error: true,
        })
        return
      }

      setFeedback({
        title: 'Webhook created',
        message: `Webhook ${data?.webhook_id ?? ''} created for ${trimmedOwner}/${trimmedRepo}.`,
        details: [],
        error: false,
      })
      setRepo('')
    } catch (cause: unknown) {
      setFeedback({
        title: 'Webhook creation failed',
        message: cause instanceof Error ? cause.message : 'Unable to reach the server.',
        details: [],
        error: true,
      })
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="webhook-creator">
      <button
        type="button"
        aria-expanded={open}
        disabled={!githubLogin || creating}
        onClick={() => setOpen((current) => !current)}
      >
        Webhooks
      </button>

      {open && githubLogin && (
        <div className="webhook-menu">
          <h2>New GitHub webhook</h2>
          <form onSubmit={createWebhook}>
            <label>
              Repository owner
              <input
                value={owner}
                onChange={(event) => setOwner(event.target.value)}
                required
                disabled={creating}
              />
            </label>
            <label>
              Repository name
              <input
                value={repo}
                onChange={(event) => setRepo(event.target.value)}
                placeholder="my-repository"
                required
                disabled={creating}
              />
            </label>
            <label>
              Actions
              <input
                value={events}
                onChange={(event) => setEvents(event.target.value)}
                placeholder='"pull_request", "push"'
                required
                disabled={creating}
              />
            </label>
            <small className="webhook-hint">
              Comma-separated GitHub events, for example &quot;pull_request&quot;, &quot;push&quot;.
            </small>

            {validationError && <p className="auth-error">{validationError}</p>}
            {feedback && (
              <div className={feedback.error ? 'webhook-feedback-error' : 'webhook-feedback'}>
                <strong>{feedback.title}</strong>
                <p>{feedback.message}</p>
                {feedback.details.length > 0 && (
                  <ul>
                    {feedback.details.map((detail) => (
                      <li key={detail}>{detail}</li>
                    ))}
                  </ul>
                )}
              </div>
            )}

            <button type="submit" disabled={creating}>
              {creating ? 'Creating…' : 'Create webhook'}
            </button>
            <button type="button" disabled={creating} onClick={() => setOpen(false)}>
              Cancel
            </button>
          </form>
        </div>
      )}
    </div>
  )
}

export default WebhookCreator

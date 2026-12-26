import { useEffect, useState, type FormEvent } from 'react'
import { API_URL, getToken } from '../auth.ts'

// Discord channel ids are numeric snowflakes. The same id is used for the
// outgoing webhook (reaction) and for the message trigger allowlist; Discord
// itself supplies the channel name and guild id.
const CHANNEL_PATTERN = /^\d{1,20}$/

type AllowedChannel = {
  id: number
  guild_id: number
  channel_id: number
  channel_name: string
}

type InviteGuild = {
  id: string
  name: string
}

type InviteResponse = {
  url: string
  guilds: InviteGuild[]
}

type Feedback = {
  title: string
  message: string
  details: string[]
  error: boolean
}

type DiscordSetupProps = {
  discordLogin: string
}

function errorTitle(status: number, reauthorize: boolean | undefined): string {
  if (reauthorize || status === 401) return 'Discord connection needs attention'
  if (status === 403) return 'Missing Discord permissions'
  if (status === 404) return 'Channel or connection not found'
  if (status === 409) return 'Webhook already exists'
  if (status === 400) return 'Validation failed'
  return 'Discord request failed'
}

function failure(cause: unknown, title = 'Discord request failed'): Feedback {
  return {
    title,
    message: cause instanceof Error ? cause.message : 'Unable to reach the server.',
    details: [],
    error: true,
  }
}

async function readError(response: Response): Promise<Feedback> {
  const data = (await response.json().catch(() => null)) as
    | { error?: string; reauthorize?: boolean }
    | null
  return {
    title: errorTitle(response.status, data?.reauthorize),
    message: data?.reauthorize
      ? 'Discord needs to be reconnected first.'
      : (data?.error ?? 'Unable to complete the request.'),
    details: [`HTTP ${response.status}`],
    error: true,
  }
}

function DiscordSetup({ discordLogin }: DiscordSetupProps) {
  const [open, setOpen] = useState(false)
  const [webhookChannel, setWebhookChannel] = useState('')
  const [triggerChannel, setTriggerChannel] = useState('')
  const [channels, setChannels] = useState<AllowedChannel[]>([])
  const [guilds, setGuilds] = useState<InviteGuild[]>([])
  const [selectedGuild, setSelectedGuild] = useState('')
  const [inviting, setInviting] = useState(false)
  const [creating, setCreating] = useState(false)
  const [busyChannel, setBusyChannel] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  // The connection is loaded asynchronously by the services page.
  useEffect(() => {
    if (!discordLogin) setOpen(false)
  }, [discordLogin])

  async function loadChannels() {
    const token = getToken()
    if (!token) return
    try {
      const response = await fetch(`${API_URL}/services/discord/channels`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      if (!response.ok) return
      setChannels((await response.json()) as AllowedChannel[])
    } catch {
      // Keep the last known list; errors surface through the action feedback.
    }
  }

  async function loadInvite() {
    const token = getToken()
    if (!token) return
    try {
      const response = await fetch(`${API_URL}/providers/discord/bot-invite`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      if (!response.ok) return
      const data = (await response.json()) as InviteResponse
      setGuilds(data.guilds)
    } catch {
      // The invite button reports errors when it is actually used.
    }
  }

  useEffect(() => {
    if (open && discordLogin) {
      void loadChannels()
      void loadInvite()
    }
  }, [open, discordLogin])

  async function inviteBot() {
    const token = getToken()
    if (!token) {
      setFeedback({ title: 'Not authenticated', message: 'Please log in again.', details: [], error: true })
      return
    }

    setInviting(true)
    setFeedback(null)
    try {
      const query = selectedGuild ? `?guild_id=${encodeURIComponent(selectedGuild)}` : ''
      const response = await fetch(`${API_URL}/providers/discord/bot-invite${query}`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      if (!response.ok) {
        setFeedback(await readError(response))
        return
      }
      const data = (await response.json()) as InviteResponse
      window.location.assign(data.url)
    } catch (cause: unknown) {
      setFeedback(failure(cause, 'Could not open Discord'))
    } finally {
      setInviting(false)
    }
  }

  async function createWebhook(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFeedback(null)
    const channel = webhookChannel.trim()
    if (!CHANNEL_PATTERN.test(channel)) {
      setFeedback({ title: 'Validation failed', message: 'Enter a numeric Discord channel id.', details: [], error: true })
      return
    }
    const token = getToken()
    if (!token) {
      setFeedback({ title: 'Not authenticated', message: 'Please log in again.', details: [], error: true })
      return
    }

    setCreating(true)
    try {
      const response = await fetch(`${API_URL}/services/discord/webhooks`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({ target: channel, events: ['message'] }),
      })
      if (!response.ok) {
        setFeedback(await readError(response))
        return
      }
      const data = (await response.json().catch(() => null)) as { webhook_id?: number } | null
      setFeedback({
        title: 'Webhook created',
        message: `Webhook ${data?.webhook_id ?? ''} created for channel ${channel}.`,
        details: [],
        error: false,
      })
      setWebhookChannel('')
    } catch (cause: unknown) {
      setFeedback(failure(cause))
    } finally {
      setCreating(false)
    }
  }

  async function allowChannel(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFeedback(null)
    const channel = triggerChannel.trim()
    if (!CHANNEL_PATTERN.test(channel)) {
      setFeedback({ title: 'Validation failed', message: 'Enter a numeric Discord channel id.', details: [], error: true })
      return
    }
    const token = getToken()
    if (!token) {
      setFeedback({ title: 'Not authenticated', message: 'Please log in again.', details: [], error: true })
      return
    }

    setBusyChannel(channel)
    try {
      const response = await fetch(`${API_URL}/services/discord/channels`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({ channel_id: channel }),
      })
      if (!response.ok) {
        setFeedback(await readError(response))
        return
      }
      const created = (await response.json()) as AllowedChannel
      setChannels((current) => [
        ...current.filter((item) => item.channel_id !== created.channel_id),
        created,
      ])
      setTriggerChannel('')
      setFeedback({
        title: 'Channel enabled',
        message: `Messages in #${created.channel_name} can now trigger workflows.`,
        details: [],
        error: false,
      })
    } catch (cause: unknown) {
      setFeedback(failure(cause))
    } finally {
      setBusyChannel(null)
    }
  }

  async function removeChannel(channel: AllowedChannel) {
    const token = getToken()
    if (!token) return
    setBusyChannel(String(channel.channel_id))
    setFeedback(null)
    try {
      const response = await fetch(`${API_URL}/services/discord/channels/${channel.channel_id}`, {
        method: 'DELETE',
        headers: { Authorization: `Bearer ${token}` },
      })
      if (!response.ok) {
        setFeedback(await readError(response))
        return
      }
      setChannels((current) => current.filter((item) => item.channel_id !== channel.channel_id))
      setFeedback({
        title: 'Channel disabled',
        message: `#${channel.channel_name} no longer triggers workflows.`,
        details: [],
        error: false,
      })
    } catch (cause: unknown) {
      setFeedback(failure(cause))
    } finally {
      setBusyChannel(null)
    }
  }

  return (
    <div className="webhook-creator">
      <button
        type="button"
        aria-expanded={open}
        disabled={!discordLogin || creating || inviting || busyChannel !== null}
        onClick={() => setOpen((current) => !current)}
      >
        Discord
      </button>

      {open && discordLogin && (
        <div className="webhook-menu discord-menu">
          <h2>Discord setup</h2>

          <div className="discord-invite">
            <strong>Add the bot to a server</strong>
            <label>
              Server
              <select
                value={selectedGuild}
                onChange={(event) => setSelectedGuild(event.target.value)}
                disabled={inviting}
              >
                <option value="">Any server (choose in Discord)</option>
                {guilds.map((guild) => (
                  <option key={guild.id} value={guild.id}>{guild.name}</option>
                ))}
              </select>
            </label>
            <small className="webhook-hint">
              Opens Discord with the bot permissions AREA needs. Pick a server where you are an admin.
            </small>
            <button type="button" disabled={inviting} onClick={() => void inviteBot()}>
              {inviting ? 'Opening Discord…' : 'Add bot to server'}
            </button>
          </div>

          <form onSubmit={createWebhook}>
            <label>
              Channel webhook (reaction)
              <input
                value={webhookChannel}
                onChange={(event) => setWebhookChannel(event.target.value)}
                placeholder="123456789012345678"
                required
                disabled={creating}
              />
            </label>
            <small className="webhook-hint">
              Installs an AREA webhook in the channel so workflows can post messages there.
            </small>
            <button type="submit" disabled={creating}>
              {creating ? 'Creating…' : 'Create webhook'}
            </button>
          </form>

          <form onSubmit={allowChannel}>
            <label>
              Message trigger channel
              <input
                value={triggerChannel}
                onChange={(event) => setTriggerChannel(event.target.value)}
                placeholder="123456789012345678"
                required
                disabled={busyChannel !== null}
              />
            </label>
            <small className="webhook-hint">
              Allow messages in this channel to trigger the &quot;On message&quot; action.
            </small>
            <button type="submit" disabled={busyChannel !== null}>
              {busyChannel !== null ? 'Saving…' : 'Enable messages'}
            </button>
          </form>

          <div className="discord-channels">
            <strong>Channels that trigger workflows</strong>
            {channels.length === 0 ? (
              <small className="webhook-hint">None yet. Add a channel above.</small>
            ) : (
              <ul>
                {channels.map((channel) => (
                  <li key={channel.channel_id}>
                    <span>#{channel.channel_name}</span>
                    <button
                      type="button"
                      disabled={busyChannel !== null}
                      onClick={() => void removeChannel(channel)}
                    >
                      Remove
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </div>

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

          <button type="button" disabled={creating || inviting || busyChannel !== null} onClick={() => setOpen(false)}>
            Done
          </button>
        </div>
      )}
    </div>
  )
}

export default DiscordSetup

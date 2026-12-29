# Discord webhooks and message triggers

Discord integrates with AREA in two directions, which are easy to confuse:

- **Incoming webhooks are outbound.** A Discord "incoming webhook" is a URL
  *AREA posts to* in order to publish a message in a channel. Discord never
  calls that URL back, so it cannot be an Action. It backs the **Send Discord
  message** reaction.
- **Messages arrive over the Gateway.** Discord has no HTTP webhook for guild
  channel messages: its app-level HTTP Webhook Events only cover authorization,
  entitlements and Social SDK lobby/DM events. To trigger workflows from
  "user sent a message in channel X", AREA runs a Discord Gateway (WebSocket)
  listener and converts `MESSAGE_CREATE` into the same `contracts.Event` that
  GitHub webhooks produce. From the dispatcher onwards both use the identical
  worker, matcher and reaction registry.

`POST /webhooks/discord` is intentionally **not** registered. Discord cannot
send a signed HTTP delivery there.

## Configuration

Add to `.env` (never commit real credentials):

```env
DISCORD_ID=your_oauth_client_id
DISCORD_SECRET=your_oauth_client_secret
DISCORD_REDIRECT_URL=http://localhost:8080/providers/oauth/discord/callback
DISCORD_BOT_TOKEN=a_bot_token_with_manage_webhooks
DISCORD_API_URL=https://discord.com/api/v10
```

- The OAuth variables are for the user connection
  (`GET /providers/oauth/discord`); scopes are `identify` and `guilds`. The
  callback URL must match the value in the Discord application exactly.
- `DISCORD_BOT_TOKEN` is server-side only. It is used both to install channel
  webhooks (`POST /channels/{id}/webhooks`, needs `MANAGE_WEBHOOKS`) and to
  connect to the Gateway. Invite the bot to the guild you want to watch.
- In the Discord developer portal enable the **GUILD_MESSAGES** and
  **MESSAGE_CONTENT** intents. `MESSAGE_CONTENT` is privileged: without it the
  action still fires but the message content attribute is empty.
- `DISCORD_API_URL` is optional and defaults to `https://discord.com/api/v10`.
- No extra redirect URI is needed to invite the bot. The invite link has no
  `redirect_uri`, so Discord redirects to the application's first registered
  URI — the AREA callback. That callback recognizes the bot-invite return (no
  `code` and no `state`) and redirects to the frontend with
  `?source=discord-bot`, avoiding both the invalid-URI error and the old
  `Session state is not set properly` error.
- If the bot token is absent the API still starts; webhook creation and the
  Gateway listener simply log that Discord is unavailable.

Docker Compose passes all five variables to the backend.

## Adding the bot to a server

```
GET /providers/discord/bot-invite            -> {"url": "...", "guilds": [...]}
GET /providers/discord/bot-invite?guild_id=X -> same URL with that server preselected
```

Requires the AREA JWT and a connected Discord account. The handler:

- reads `DISCORD_ID` from the environment;
- uses the **saved user OAuth token** to call `GET /users/@me/guilds`, and
  returns only the guilds where the user is admin or can manage the server;
- builds the invite URL with `scope=bot` and the permission bits AREA needs
  (view channels, send messages, read message history, manage webhooks);
- detects `bot_require_code_grant` on the application (via
  `GET /oauth2/applications/@me` with the bot token). When that portal option
  is enabled, Discord rejects a simple bot invite with *« integration requires
  code grant »*, so the handler builds the full flow instead: `response_type=code`,
  the registered AREA callback as `redirect_uri`, and an AREA `state` stored in
  the session. The callback exchanges the code and redirects to the frontend
  with `?source=discord-bot`, without creating a service connection. When the
  option is off, the callback-less flow is used;
- never exposes the bot token or the user token in the response.

If the guild lookup fails, the generic invite URL is still returned (the user
can pick a server in Discord). An expired Discord connection returns `401` with
`reauthorize: true`, as elsewhere.

## Enabling a message trigger (per-user allowlist)

The bot sees every message in its guilds, so AREA must not fan those out to all
users. Each user explicitly allows channels; the Gateway listener checks that
allowlist before queueing anything, and the worker resolves the owning user
from the same row.

```
GET    /services/discord/channels              -> list the user's allowed channels
POST   /services/discord/channels              -> {"channel_id": "123456789012345678"}
DELETE /services/discord/channels/:channel_id  -> remove a channel
```

All three require the AREA JWT and a connected Discord account. `POST` verifies
the channel through Discord's REST API (so only channels the bot can see are
accepted), stores `guild_id`, `channel_id` and `channel_name`, and is idempotent
per connection/channel. The stored `service_connection_id` is never included in
a response. An expired Discord OAuth token returns `401` with
`"reauthorize": true`.

The new table is `discord_channel_subscriptions` in the database init script;
a fresh volume is required on an existing deployment (`docker compose down -v`).

## The Action

The seeded catalog action is **On message** (`Discord`). The Gateway listener
normalizes each allowed `MESSAGE_CREATE` into:

| Field | Value |
| --- | --- |
| `service` | `Discord` |
| `type` | `message_create` |
| `delivery_id` | Discord message id (used for de-duplication) |
| `resource_id` / `resource_name` | channel id / channel name |
| `attributes` | `author_id`, `author_name`, `guild_id`, `guild_name`, `message_content` |

Messages from bots and webhook messages are ignored — the latter prevents the
**Send Discord message** reaction from triggering itself in a loop. The
listener never logs message content or author details, only message and channel
ids.

`workflows.MatchForEvent` maps `Discord/message_create` to **On message**. A
workflow with no condition takes its true branch.

### Condition: Contains keyword

The catalog condition **Contains keyword** (`Discord`) evaluates the
`message_content` attribute against a keyword configured **per workflow** in
the `workflows.condition_keyword` column (not on the shared `conditions` table,
so each user's workflows keep their own keyword):

- comparison is case-insensitive (`strings.Contains` on lowercased strings);
- an empty or missing keyword takes the false branch, so a workflow with only
  a true reaction simply does not fire;
- connect the condition's `out-1` handle to the reaction to run on a match and
  `out-2` to the reaction to run otherwise.

In the editor, selecting `Discord · Contains keyword` shows a **Keyword** input
inside the condition node; its value is sent with the workflow graph and
validated to 255 characters or fewer.

## Creating the reaction's channel webhook

```
POST /services/discord/webhooks
Authorization: Bearer <AREA JWT>
Content-Type: application/json

{"target": "123456789012345678", "events": ["message"]}
```

`target` is a channel id (numeric snowflake). The generic route
`POST /services/:service/webhooks` with `service = discord` works identically.
The `events` field exists only because the generic create endpoint requires it;
Discord channel webhooks do not subscribe to events, and `message` is the single
logical value. The channel is resolved through Discord's API before anything is
stored.

The webhook token returned by Discord is stored in `discord_webhooks` and never
appears in a response or a log. Errors are mapped without leaking credentials:
`403` means the bot lacks `MANAGE_WEBHOOKS`, `404` means the channel was not
found, `401` means the bot token was rejected, `409` means a webhook already
exists for that channel.

## The reaction

The seeded reaction **Send Discord message**
(`services/reactions/sendmessage.go`) is registered alongside the GitHub
reactions. When a workflow fires (from GitHub **or** from a Discord message) it:

1. reads the owner of the workflow (never a user id from the payload);
2. loads that user's most recently installed Discord webhook credential;
3. posts through `POST /webhooks/{id}/{token}?wait=true` — for a Discord
   message trigger:
   ```
   AREA - new message from <author> in <server>, #<channel>
   ```
   For every other trigger (for example GitHub's **On pull request**), the
   catalog action name and its service are reported instead:
   ```
   AREA - New action : <action name> triggered by service <service>
   ```
   (falls back to the raw event type/service if the catalog lookup fails).

Content is collapsed to one line, bounded to 2000 characters and sent with
`allowed_mentions.parse = []` so third-party text cannot ping `@everyone`. If
the user has no Discord webhook, the reaction returns a safe error and nothing
is sent. Because the workflow model has no per-node configuration, the latest
installed webhook is used as the default target.

## Frontend

The **Services** page (`application/frontend/src/pages/services.tsx`) now shows
a **Connect** button on the Discord row, exactly like GitHub. It calls
`GET /providers/oauth/discord`, opens the returned authorization URL and, after
the callback, displays the connected account name.

Once connected, the **Discord** button opens a small setup menu
(`src/components/discordSetup.tsx`) with:

- an **Add the bot to a server** section: a server dropdown populated from
  `GET /providers/discord/bot-invite` and a button that opens the generated
  Discord invite URL. Leaving the dropdown on « Any server » lets Discord show
  its own picker;
- a **channel webhook** field that posts
  `{"target":"<channel id>","events":["message"]}` to
  `POST /services/discord/webhooks` (the reaction target);
- a **message trigger channel** field that posts
  `{"channel_id":"<channel id>"}` to `POST /services/discord/channels`;
- the list of enabled channels with a **Remove** button calling
  `DELETE /services/discord/channels/:channel_id`.

Channel ids are validated in the browser before the request, and the same
clear error boxes used by the GitHub webhook form report backend failures.

## Manual test

1. Set the variables above, enable the intents, invite the bot, restart the
   backend.
2. Register/login, then connect Discord through `GET /providers/oauth/discord`.
3. `POST /services/discord/channels` with a channel id visible to the bot.
4. `POST /services/discord/webhooks` for the same channel so the reaction has
   somewhere to post.
5. Create a workflow with the Discord action **On message** and the reaction
   **Send Discord message** (catalog ids from `GET /node-catalog`).
6. Send a message in the channel: the Gateway listener queues it and the bot
   posts the AREA message back. Messages posted by the bot itself are ignored.

Automated tests use an `httptest` Discord API, an `EventSink` fake and SQLite —
no real tokens and no Gateway connection:

```bash
cd application/backend/src
go test ./...
```

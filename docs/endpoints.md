# API Endpoints

The backend serves an OpenAPI description and a browsable Swagger UI at `/swagger/*any`
(`/swagger/index.html`). **The generated document in `application/backend/src/docs/` is authoritative for
the routes that exist.** This page separates what is implemented at Milestone 2 from what is still
planned, so that a planned route is never mistaken for a working one.

Legend: **Implemented** = registered in `application/backend/src/main.go`; **Planned** = intended for a
later milestone and not yet registered.

## Implemented routes

| Method | Path | Authentication | Purpose |
|---|---|---|---|
| `POST` | `/register` | none | Create a local account, return a JWT |
| `POST` | `/login` | none | Authenticate, return a JWT |
| `GET` | `/health` | none | Bounded parallel health report: database, hook worker, Discord Gateway (if configured), GitHub/Discord OAuth APIs |
| `GET` | `/swagger/*any` | none | Swagger UI / OpenAPI JSON |
| `GET` | `/services` | Bearer JWT | List available services |
| `GET` | `/services/connections` | Bearer JWT | List the current user's service connections |
| `GET` | `/node-catalog` | Bearer JWT | List actions, conditions and reactions with their service |
| `GET` | `/workflows` | Bearer JWT | List workflows owned by the current user |
| `POST` | `/workflows` | Bearer JWT | Create a workflow from a validated node/edge graph |
| `GET` | `/providers/oauth/github` | Bearer JWT | Start GitHub OAuth; returns the authorization URL |
| `GET` | `/providers/oauth/github/callback` | OAuth `state` in cookie session | Exchange code, store connection, redirect to frontend `/services` |
| `GET` | `/providers/oauth/discord` | Bearer JWT | Start Discord OAuth; returns the authorization URL |
| `GET` | `/providers/oauth/discord/callback` | OAuth `state` in cookie session | Exchange code, store connection, redirect to frontend `/services` |
| `GET` | `/providers/discord/bot-invite` | Bearer JWT | Build a bot invite URL from env config + saved Discord connection |
| `GET` | `/users/me` | Bearer JWT | Return the authenticated user's profile |
| `GET` | `/admin` | Bearer JWT (`admin`) | Administration overview and recent audit entries (`ENG-ADMIN`) |
| `GET` | `/admin/users` | Bearer JWT (`admin`) | Inspect users without password hashes or tokens |
| `GET` | `/admin/users/:id` | Bearer JWT (`admin`) | Inspect one user's safe fields and connected service names |
| `PATCH` | `/admin/users/:id` | Bearer JWT (`admin`) | Enable/disable a user or change role; audited |
| `GET` | `/admin/users/:id/areas` | Bearer JWT (`admin`) | Inspect a user's AREA definitions without third-party tokens |
| `GET` | `/admin/services` | Bearer JWT (`admin`) | Inspect services and active state |
| `GET` | `/admin/services/:id` | Bearer JWT (`admin`) | Inspect one service |
| `PATCH` | `/admin/services/:id` | Bearer JWT (`admin`) | Enable/disable a service; audited |
| `GET` | `/admin/audit` | Bearer JWT (`admin`) | List administrative actions with actor and time |

The seeded administrator signs in through the normal `POST /login` with
`admin@area.com` / `Area2026!`. Admin routes are gated by `guard.AdminGuard`,
which re-checks the account's `active` flag and role in the database on every
request, so disabled users' existing JWTs stop working immediately.
| `POST` | `/services/github/webhooks` | Bearer JWT | Create a GitHub repository webhook |
| `POST` | `/services/discord/webhooks` | Bearer JWT | Install a Discord channel webhook (bot token with `MANAGE_WEBHOOKS`) |
| `GET` | `/services/discord/channels` | Bearer JWT | List the Discord channels allowed to trigger workflows |
| `POST` | `/services/discord/channels` | Bearer JWT | Allow a Discord channel to trigger workflows |
| `DELETE` | `/services/discord/channels/:channel_id` | Bearer JWT | Stop a Discord channel from triggering workflows |
| `POST` | `/services/:service/webhooks` | Bearer JWT | Create a webhook for any registered service |
| `POST` | `/webhooks/github` | `X-Hub-Signature-256` | Receive a GitHub delivery; acknowledge with `202` |
| `POST` | `/webhooks/:service` | service-specific signature | Generic delivery receiver for registered services |

Discord has **no** `/webhooks/discord` route: incoming Discord webhooks are
outbound (AREA posts to Discord), and Discord's HTTP Webhook Events do not
cover guild channel messages. Discord messages instead arrive through a Gateway
listener and are matched by the **On message** catalog action; the channels that
count are configured through `/services/discord/channels`. See
`docs/discord-webhooks.md`.

Protected routes use `guard.JwtGuard()`: `Authorization: Bearer <jwt>`. Webhook receiver routes do **not**
use an AREA JWT because external providers cannot provide one; they are authenticated by signature.

Regenerate the served documentation with:

```bash
cd application/backend/src
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --parseDependency --parseInternal
```

## Planned routes (not implemented at MVP)

These were part of the original API sketch. They are kept for traceability and are not in Swagger.

### Authentication and users

- `/register/confirm` → POST confirm an account (email confirmation was never decided)
- `/logout` → POST logout
- `/login/oidc`, `/login/oidc/callback` → OIDC login (issue #52)
- `PATCH /users/me` → update the current profile (`GET /users/me` is implemented, see above)
- `/users` → GET all users; `/users/:id` → GET/DELETE a user

### Services

- `/services/:id` → GET a specific service
- `/services/:id/connect` → POST connect to a service (GitHub is currently at
  `/providers/oauth/github`)
- `/services/connections/:id` → DELETE disconnect
- `/services/:id/actions` → GET actions for a service (see `/node-catalog` instead)
- `/services/:id/connect/callback` → GET generic OAuth callback

### Workflows

- `/workflows/:id` → GET/PATCH/DELETE
- `/workflows/:id/enable`, `/workflows/:id/disable` → POST
- `/workflows/:id/executions` → GET execution history
- `/workflows/:id/nodes` → GET/PATCH node representation
- `/workflows/triggers`, `/workflows/reactions`, `/workflows/conditions` and their `:id` routes

These would replace the current single-row workflow model with a general node graph. See
`docs/architecture/overview.md` §5.5 for the implemented model.

### Webhooks

- `/webhooks/:service_id` was the original sketch; the implemented generic receiver is
  `/webhooks/:service` (service **name**, e.g. `GitHub`), with `/webhooks/github` kept as the legacy route.

## Related documentation

- `docs/architecture/overview.md` — runtime flows and component view
- `docs/database.md` — actual schema
- `docs/github-webhooks.md` — webhook setup, OAuth scopes and extension guide
- `docs/discord-webhooks.md` — Discord channel webhooks and the Send Discord message reaction

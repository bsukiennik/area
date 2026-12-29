# Core architecture overview

This is the **as-built** technical description of the AREA system at Milestone 2. It complements, rather
than replaces, the technology-selection documents in `docs/architecture/comparative.md` and
`docs/{backend,frontend,mobile,persistance}/comparative.md`: those explain *why* a stack was chosen,
this document explains *what was built and how it fits together*.

- **Status:** first version, written for the MVP review.
- **Verified against:** working tree on 2026-12-14; routes checked against `application/backend/src/main.go`
  and the generated Swagger document; schema checked against `application/database/init/001_init.sql`.
- **Authoritative sources:** the served Swagger UI (`/swagger/index.html`) is authoritative for implemented
  HTTP routes, `001_init.sql` for the schema, and this document for structure and runtime behavior.
- **Scope:** Milestone 2 / MVP. Planned final-product work is listed only as a limitation or follow-up.

## 1. Context and scope

AREA lets a user save a workflow composed of a trigger (an *Action*), an optional *Condition*, and one or
more *Reactions*. A web service sends an event without a client being open; the server matches it against
saved workflows and calls the configured external service back.

```mermaid
flowchart LR
    WebUser["Web user"] --> Web["React / Vite client<br/>localhost:5173"]
    MobileUser["Mobile user"] --> Mobile["React Native client"]
    Web -->|"HTTP JSON + Bearer JWT"| API
    Mobile -->|"HTTP JSON"| API
    API["Go / Gin API<br/>localhost:8080"] --> PG[("PostgreSQL 16")]
    API -->|"OAuth 2.0 + REST"| GH["GitHub"]
    GH -->|"signed webhook POST<br/>/webhooks/github"| API
```

At MVP, only GitHub is implemented. GitHub is used in three distinct roles:

1. **Identity provider for service connections** — OAuth 2.0 grants a token stored per user.
2. **Event source (Action)** — repository webhooks deliver `pull_request` events.
3. **Reaction target** — the API posts comments and approves pull requests with the stored token.

The web/mobile clients own presentation and interaction; all business rules, workflow evaluation and
external calls live in the server. This matches the subject's client/server contract requirement.

## 2. Deployment and container view

`docker-compose.yml` defines three local containers. This is a reproducible **development** deployment,
not a production-hardened topology.

| Component | Runtime | Address | Persistence / config | Notes |
|---|---|---|---|---|
| `db` | `postgres:16-alpine` | `localhost:5432` | `db_data` volume; `POSTGRES_*` env vars | `init/*.sql` runs only on a **fresh** volume. `pg_isready` healthcheck (5s interval, 3s timeout, 10 retries). |
| `backend` | `golang:1.26-alpine`, `go run .` | `localhost:8080` | `DATABASE_URL`, `JWT_SECRET`, `SESSION_SECRET`, `FRONTEND_ORIGIN`, `PORT`, GitHub OAuth/webhook env vars | Starts only after `db` is healthy. Healthcheck is `nc -z localhost:8080` (port only, **not** `/health`). |
| `frontend` | `node:24-alpine`, `pnpm run dev` | `localhost:5173` | `VITE_API_URL`; source bind mount plus anonymous `/app/node_modules` volume | Starts only after `backend` is healthy. |

```mermaid
flowchart TB
    subgraph Compose["Docker Compose network"]
        direction LR
        Frontend["frontend<br/>Vite dev server :5173"] -->|"VITE_API_URL"| Backend["backend<br/>Gin :8080"]
        Backend -->|"DATABASE_URL<br/>healthcheck waits"| DB["db<br/>PostgreSQL :5432"]
        DB --> Volume[("db_data")]
    end
    Browser["Browser"] --> Frontend
    GitHub["GitHub"] -->|"webhook delivery"| Backend
    Backend -->|"OAuth + REST"| GitHub
    Tunnel["ngrok HTTPS tunnel"] -.->|"public /webhooks/github URL"| Backend
```

Startup sequence in `application/backend/src/main.go`:

1. `loadEnvironment()` — load `.env` when present.
2. `setupDatabase()` — open PostgreSQL with GORM, fail fast on error, then `seed.Seed(db)` (idempotent
   catalog rows: GitHub service, `On pull request`, `Branch is main`, `Add comment`, `Approve pull request`).
3. `newRouter()` — Gin router with cookie sessions (`SESSION_SECRET`) and origin-restricting CORS middleware.
4. `setupWebhooks()` — load GitHub config, build the service-adapter registry and reaction registry,
   construct the worker/service and start `worker.Start(ctx)` in a goroutine. Missing GitHub webhook config
   is logged and does not stop the rest of the API.
5. `registerRoutes()` — register all routes.
6. `run()` — listen on `:$PORT`.

## 3. Backend component view

The backend is a **modular monolith**: one Go binary, but with package boundaries that keep provider-specific
code out of the webhook core and keep the workflow domain independent of delivery. `contracts` is the
dependency-inversion boundary; `main.go` is the composition root.

| Package | Responsibility | Key dependencies |
|---|---|---|
| `main.go` | Composition root: config, DB, router, webhook wiring, route registration | all feature packages |
| `auth` | Local registration/login, bcrypt hashes, HS256 JWT generation (24 h) | `gorm`, `jwt` |
| `guard` | Bearer-JWT middleware (with DB active/role re-check), `AdminGuard`; sets `user_id`, `email`, `role` in the Gin context | `jwt`, `gorm` |
| `admin` | `ENG-ADMIN` administration area: safe user/service/AREA inspection, disable actions, append-only audit log | `guard`, `gorm` |
| `users` | `GET /users/me` | `auth` |
| `services` | Service catalog model and `GET /services` | `gorm` |
| `providers` | GitHub OAuth start/callback, stored connections, `GET /services/connections` | `services`, `oauth2`, sessions, `gorm` |
| `nodecatalog` | `GET /node-catalog`: actions, conditions, reactions joined with services | `gorm` |
| `workflows` | Workflow node/graph types, creation/list, ownership filter, event matching and condition evaluation | `contracts`, `gorm` |
| `services/githubapi` | GitHub REST adapter: repository lookup, hook creation, issue comments, PR approval | standard library only |
| `services/webhooks` | Service-agnostic core: receiver, create use case, registry, subscriptions, dispatcher, worker, reaction registry | `contracts`, `gorm` |
| `services/webhooks/github` | GitHub adapter: config, signature verification, payload normalization, creator, event allow-list | `contracts`, `githubapi` |
| `services/reactions` | `Add comment`, `Approve pull request` handlers | `contracts`, `githubapi` |
| `contracts` | Neutral DTOs and ports (`Event`, `Connection`, `Creator`, `Receiver`, `ReactionHandler`, …) | none |
| `health` | `GET /health`, bounded database check | `gorm` |
| `seed` | Idempotent startup seed of the GitHub catalog | `gorm` |
| `docs` | Generated Swagger document served by the API | `swaggo` |

```mermaid
flowchart LR
    Main["main.go<br/>composition root"] --> Auth["auth"]
    Main --> Guard["guard"]
    Main --> Users["users"]
    Main --> Services["services"]
    Main --> Providers["providers"]
    Main --> Catalog["nodecatalog"]
    Main --> Workflows["workflows"]
    Main --> Health["health"]
    Main --> Seed["seed"]
    Main --> Webhooks["webhooks core"]
    Main --> GHAdapter["webhooks/github"]
    Main --> Reactions["reactions"]
    Main --> GHAPI["githubapi"]
    Users --> Auth
    Providers --> Services
    Webhooks --> Contracts["contracts"]
    GHAdapter --> Contracts
    GHAdapter --> GHAPI
    Workflows --> Contracts
    Reactions --> Contracts
    Reactions --> GHAPI
```

Dependency rules enforced by this layout:

- **The webhook core never parses a provider payload.** The GitHub adapter converts a delivery into a
  neutral `contracts.Event`; the core only sees that type.
- **The workflow domain never imports the webhook delivery layer.** `workflows.MatchForEvent` is injected
  into the worker as a `WorkflowMatcher` function port.
- **Reactions know nothing about webhooks or matching.** They receive a `contracts.ReactionContext`.
- **Adding a service** should require a new adapter plus registry registrations in `main.go`, not edits
  to the delivery core. `services/webhooks/receiver_test.go` proves this with a fake `Calendar` service.

## 4. Data model

The schema is created by `application/database/init/001_init.sql`. There is no migration tool at MVP: the
init script runs only when the PostgreSQL volume is first created, so later schema changes require a
rebuilt volume (`docker compose down -v`) or a manual migration.

```mermaid
erDiagram
    USERS ||--o{ SERVICE_CONNECTIONS : owns
    SERVICES ||--o{ SERVICE_CONNECTIONS : "connected through"
    SERVICE_CONNECTIONS ||--o{ WEBHOOK_SUBSCRIPTIONS : registers
    SERVICES ||--o{ ACTIONS : publishes
    SERVICES ||--o{ CONDITIONS : publishes
    SERVICES ||--o{ REACTIONS : publishes
    USERS ||--o{ WORKFLOWS : owns
    ACTIONS ||--o{ WORKFLOWS : "action_id"
    CONDITIONS |o--o{ WORKFLOWS : "condition_id"
    REACTIONS |o--o{ WORKFLOWS : "reaction_true_id"
    REACTIONS |o--o{ WORKFLOWS : "reaction_false_id"
```

| Table | Purpose | Notable columns / constraints |
|---|---|---|
| `users` | Local accounts | `password_hash`, `role` (`user`/`admin`), `active`; unique `email` |
| `services` | External service catalog | unique `name`, `active` flag; `GitHub` and `Discord` seeded |
| `admin_audit_log` | Append-only administrative action log | actor id/email, action, target, details, timestamp; UPDATE/DELETE rejected by trigger |
| `service_connections` | Per-user OAuth credentials | `external_account_id`, `account_name`, `access_token`, `token_expires_at`; FK to `users` and `services`, both `ON DELETE CASCADE` |
| `webhook_subscriptions` | AREA-managed hooks | `webhook_id`, `repository_id`, `repository_name`; unique `(service_connection_id, repository_id)`; no credentials stored here |
| `actions`, `conditions`, `reactions` | Node catalog | unique `(service_id, name)`, descriptions |
| `workflows` | Saved user workflows | `owner_id`, `action_id`, nullable `condition_id`, `reaction_true_id`, `reaction_false_id` |

The workflow check constraint encodes two valid shapes:

- no condition → `reaction_true_id` required, `reaction_false_id` must be null;
- condition present → at least one of the two reactions required.

Every table has `created_at`/`updated_at` and a trigger that refreshes `updated_at` on update. There is
**no workflow-execution history table** and no refresh-token table (the SQL is commented out).

## 5. Runtime flows

### 5.1 Local authentication

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API (auth + guard)
    participant D as PostgreSQL
    C->>A: POST /register or /login {email, password}
    A->>D: create or look up users row
    A-->>C: 201/200 + HS256 JWT (24 h, JWT_SECRET)
    C->>A: GET /services with Authorization: Bearer <jwt>
    A->>A: guard.JwtGuard verifies signature/expiry, sets user_id/email/role
    A-->>C: JSON response
```

### 5.2 GitHub OAuth connection

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API (providers)
    participant S as Cookie session
    participant G as GitHub
    participant D as PostgreSQL
    C->>A: GET /providers/oauth/github (JWT)
    A->>S: save state + user_id
    A-->>C: {url: GitHub authorization URL}
    C->>G: user authorizes with read:user, write:repo_hook, repo
    G->>A: GET /providers/oauth/github/callback?code&state
    A->>S: compare saved state, then clear it
    A->>G: exchange code for access token, GET /user
    A->>D: insert service_connections row
    A-->>C: 303 redirect to FRONTEND_ORIGIN/services?id&login&source
```

### 5.3 Webhook creation

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API (webhooks core)
    participant R as GitHub adapter
    participant G as GitHub REST
    participant D as PostgreSQL
    C->>A: POST /services/github/webhooks {owner, repo, events}
    A->>R: Validate + Resolve repository with stored token
    R->>G: GET /repos/{owner}/{repo}
    A->>D: findSubscription(connection, repository) — reject duplicates
    A->>R: Create hook (public URL from GITHUB_WEBHOOK_URL, secret from env)
    R->>G: POST /repos/{owner}/{repo}/hooks
    A->>D: INSERT webhook_subscriptions
    A-->>C: 201 + webhook/repository identifiers
```

The client never supplies the callback URL or secret; both come from server configuration.

### 5.4 Webhook delivery and reaction execution

```mermaid
sequenceDiagram
    participant G as GitHub
    participant A as API (receiver)
    participant Q as ChannelDispatcher
    participant W as Worker
    participant D as PostgreSQL
    participant X as GitHub REST
    G->>A: POST /webhooks/github (signature + delivery id + payload)
    A->>A: verify X-Hub-Signature-256, parse payload into contracts.Event
    A->>Q: Dispatch(event) — dedupe by delivery id, bounded non-blocking queue
    A-->>G: 202 Accepted (even if duplicate or queue full)
    Q->>W: consume event in background goroutine
    W->>D: subscriptionsForEvent(repository id/name)
    W->>D: connection lookup + token validity
    W->>W: workflows.MatchForEvent(owner, action, condition)
    W->>X: ReactionRegistry.Execute → comment or PR approval
```

Important semantics to be aware of:

- The queue is **in memory**: buffer 256, de-duplication window 24 h, at most 4096 remembered delivery IDs.
- `Dispatch` is non-blocking: a full queue drops the event, but GitHub still receives `202`.
- De-duplication is process-local: after a restart, a previously seen delivery may be processed again.
- Reactions run sequentially; failures are logged, not retried.
- Only `pull_request` deliveries are `Supports`-ed by the GitHub adapter.
- Only the `Branch is main` condition is implemented in `selectReaction`; an unknown condition name
  produces no reaction rather than a guess.

### 5.5 Workflow creation and listing

`POST /workflows` accepts a node/edge graph. `workflows.resolveGraph` resolves catalog names to database
IDs for the action, condition and both reactions, validates the shape, and stores one row in `workflows`.
`GET /workflows` returns only workflows owned by the authenticated user (`w.owner_id = user_id`).
`GET /node-catalog` supplies the menus used by the editor.

### 5.6 Administration (`ENG-ADMIN`)

The seeded administrator (`admin@area.com`) logs in through `POST /login` like any
other user. `guard.AdminGuard` re-checks `users.active` and `users.role` from the
database on every request, so disabling or demoting an admin (or any user)
invalidates their existing JWT immediately. All `/admin/*` responses are built
from explicit projections: `password_hash`, `service_connections.access_token`
and Discord webhook tokens are never selected or returned. State-changing
actions (`PATCH /admin/users/:id`, `PATCH /admin/services/:id`) write an
`admin_audit_log` row with actor and timestamp in the same transaction as the
change. The worker and the Discord Gateway check `services.active` and the
owner's `users.active` before running reactions, so AREA depending on a disabled
service or user stop triggering. When SYS-OBS is enabled, the admin AREA view
links to its execution records through `ADMIN_EXECUTIONS_URL` instead of storing
or duplicating run data.

### 5.7 Health check

`GET /health` is unauthenticated. Checks run in parallel, each with a 250 ms bounded context, so the
endpoint answers in well under one second even when a dependency hangs. Each dependency is reported
separately under `dependencies` with `ok`, `error` (required dependency) or `degraded` (optional
third-party provider):

- `database` (required): `SELECT 1`;
- `hook_worker` (required): worker goroutine running and its bounded delivery queue not saturated;
- `discord_gateway` (required when `DISCORD_BOT_TOKEN` is configured): Gateway WebSocket session open;
- `github_oauth` and `discord_oauth` (optional): credential-free bounded `GET` against `GITHUB_API_URL`
  (`https://api.github.com`) and `DISCORD_API_URL` (`https://discord.com/api/v10`).

A failure of any required dependency sets `status: "error"` and returns `503`; optional provider failures
are reported as `degraded` while the aggregate status stays `ok`. No connection string, token, secret or
raw error text is ever returned. The Docker Compose backend healthcheck calls `/health` with `wget`, so a
required dependency failure marks the backend container unhealthy.

## 6. Cross-cutting concerns

| Concern | Current implementation |
|---|---|
| Authentication | Local accounts with bcrypt + HS256 JWT (`JWT_SECRET`); protected routes use `guard.JwtGuardWithDB(db)` (active check), admin routes use `guard.AdminGuard(db)` |
| Third-party authorization | GitHub OAuth token per user in `service_connections`; no refresh token for GitHub OAuth Apps |
| Webhook authentication | `X-Hub-Signature-256` HMAC over the raw body with `GITHUB_WEBHOOK_SECRET`; no AREA JWT on receiver routes |
| Secrets | OAuth client id/secret, webhook secret, JWT and session secrets come from environment variables; `.env.example` holds placeholders only |
| Configuration | `loadEnvironment()`, environment variables, `GITHUB_API_URL` defaults to `https://api.github.com` |
| CORS / session | `FRONTEND_ORIGIN` allow-list; cookie session used only for the OAuth `state`/`user_id` pair |
| Error handling | Typed `ServiceError` maps expected failures to HTTP status without leaking tokens; some other handlers still return `err.Error()` on 500 |
| Reliability | Bounded in-memory queue, in-memory de-duplication, no retry/dead-letter, no execution history |
| Observability | Gin request logs, worker log lines, `/health`, Docker healthchecks |
| Testing | Unit tests for auth, contracts, seed, catalog resolution, matching, dispatcher, receivers, creator, reactions and routes; `go vet` in CI. Rules, coverage and limits: `docs/testing-policy.md` |

## 7. Architecture decisions and constraints

| Decision | Rationale | Consequence |
|---|---|---|
| Modular monolith in one Go binary | Four-person team, four-week MVP, simplest reproducible deployment | Fast to build and run; all components scale together |
| PostgreSQL + GORM | Familiar relational model for workflows and connections; see `docs/persistance/comparative.md` | Schema changes need a volume reset at MVP |
| Registry + `contracts` adapters | GitHub payloads and REST calls must not leak into the core; more services are planned | Extra indirection, but a second service needs no core rewrite |
| Async in-process worker | Webhook receivers must acknowledge quickly; reactions call external APIs | No durability across restarts; one worker, sequential execution |
| One webhook per repository per connection | Unique constraint plus idempotent creation | Duplicate creation returns `409` instead of a second hook |
| Owner-scoped workflows | A connection belongs to one user; matcher filters on `owner_id` | One user's event cannot trigger another user's workflow |
| GitHub-first MVP | Only service with OAuth credentials and webhook support implemented | Final-product breadth (5 services, OIDC, etc.) is deferred |

## 8. Extension points

- **New external service:** implement `contracts.Receiver`, `contracts.Creator` and, if needed,
  `contracts.ConnectionProvider`; register the adapter in `setupWebhooks()` and register reactions in
  `ReactionRegistry`. See `docs/github-webhooks.md`.
- **New Action:** insert a catalog row in `seed` and add the event mapping in `triggerAction`
  (`workflows/matcher.go`) plus the adapter's event allow-list.
- **New Condition:** insert a catalog row and add a branch to `selectReaction`; unknown conditions
  deliberately do nothing.
- **New Reaction:** implement `contracts.ReactionHandler`, add it to `ReactionRegistry` in `main.go` and
  seed its catalog name.

## 9. Known limitations and technical debt

1. The dispatcher, de-duplication set and worker are process-local; nothing is persisted or retried.
2. Reaction failures are logged only; there is no dead-letter queue or execution status.
3. The workflow matcher supports exactly one trigger (`pull_request`) and one condition (`Branch is main`).
4. Catalog rows may advertise conditions or services that the matcher cannot execute; they are skipped.
5. OAuth access tokens are stored in plaintext in PostgreSQL; the webhook secret is shared by all hooks.
6. OAuth callback inserts a new `service_connections` row on each completion rather than upserting.
7. There is no general schema migration tool. `001_init.sql` builds fresh volumes (with the audit append-only trigger); `seed.Seed` applies idempotent `ADD COLUMN IF NOT EXISTS` / `CREATE TABLE IF NOT EXISTS` statements on startup so existing volumes gain `services.active` and `admin_audit_log`.
8. Docker images run development servers (`go run .`, Vite dev server) rather than compiled production artifacts.
9. Resolved: the Compose backend healthcheck now calls `/health` over HTTP (`wget`), so a required dependency failure marks the container unhealthy.
10. Several handlers return raw `err.Error()` on 500; the health endpoint deliberately does not.
11. Reference documents in `docs/` have historically drifted from the code; this document and the
    generated Swagger document should be treated as the current description.

## 10. References

- Stack decisions: `docs/architecture/comparative.md` and `docs/{backend,frontend,mobile,persistance}/comparative.md`
- API: generated Swagger (`application/backend/src/docs/`), `docs/endpoints.md`
- Schema: `application/database/init/001_init.sql`, `docs/database.md`
- Webhook setup and extension guide: `docs/github-webhooks.md`
- Testing policy and coverage: `docs/testing-policy.md`

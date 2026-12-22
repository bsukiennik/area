# GitHub repository webhooks

AREA can create repository webhooks with the GitHub OAuth App connection of an
authenticated user. Webhook deliveries are received by the local backend through
a public ngrok URL.

## Configuration

Add these variables to your `.env` (start from `.env.example`; never commit real
secrets):

```env
GITHUB_WEBHOOK_URL=https://example.ngrok-free.app/webhooks/github
GITHUB_WEBHOOK_SECRET=replace_with_a_random_secret
```

- `GITHUB_WEBHOOK_URL` must be the **public** URL that GitHub can reach, ending
  in `/webhooks/github`.
- `GITHUB_WEBHOOK_SECRET` is used both when creating the webhook and when
  verifying `X-Hub-Signature-256`. Use a long random value; do not reuse the
  example value in production.
- `GITHUB_API_URL` is optional and defaults to `https://api.github.com`.

Docker Compose passes both variables to the backend. Restart the backend after
changing them:

```bash
docker compose up --build
```

## Exposing the local backend with ngrok

The backend listens on port `8080` inside Docker Compose and is published on
`localhost:8080`. Expose it with:

```bash
ngrok http 8080
```

Copy the generated HTTPS URL and set `GITHUB_WEBHOOK_URL` to that URL plus
`/webhooks/github`, for example:

```env
GITHUB_WEBHOOK_URL=https://abcd-1234.ngrok-free.app/webhooks/github
```

**The ngrok URL changes every time you restart ngrok (unless you use a reserved
domain). Whenever it changes, update `GITHUB_WEBHOOK_URL` and restart the
backend.** Webhooks already created on GitHub still point at the old URL; delete
and recreate them (or update them directly on GitHub) if you need deliveries to
go to the new URL.

## OAuth permissions

The OAuth authorization request asks for `read:user`, `write:repo_hook` and `repo`
(the last one is needed by the `Approve pull request` reaction). Users who
connected GitHub before these scopes were requested must **reconnect / reauthorize**
their GitHub account: webhook creation can be rejected with
`403 Must have admin rights to Repository`, and existing connections may need
their webhook subscriptions rebound to the new connection id. GitHub OAuth Apps
do not provide refresh tokens; an expired or revoked token also requires
reauthorization.

## Endpoints

| Method | Path | Authentication | Purpose |
| --- | --- | --- | --- |
| `POST` | `/services/github/webhooks` | AREA JWT | Create a webhook on a repository |
| `POST` | `/webhooks/github` | `X-Hub-Signature-256` | Receive GitHub deliveries (legacy route) |
| `POST` | `/webhooks/{service}` | service-specific signature | Receive deliveries for any registered service |
| `POST` | `/services/{service}/webhooks` | AREA JWT | Create a webhook for any registered service |

The webhooks core is service-agnostic. To add another service, implement
`contracts.Receiver`, `contracts.Creator` and (if needed)
`contracts.ConnectionProvider`, then call `registry.Register(receiver, creator)`
and `reactions` in `main.go`. A receiver may be `nil` for a provider with no
inbound event webhook; a test in `services/webhooks/receiver_test.go` registers
a fake "Calendar" service to prove the core is extensible. Adapters that need
to persist per-connection data can read the reserved `connection_id` attribute
injected by the core (see the Discord adapter in
`services/webhooks/discord/creator.go` and `docs/discord-webhooks.md`).

Create request:

```json
{
  "owner": "username",
  "repo": "repository",
  "events": ["push", "pull_request"]
}
```

Supported events are `push` and `pull_request`. Other events are acknowledged
but ignored. The repository id and full name are taken from GitHub's API, not
from the request. Tokens and secrets are never accepted from clients and are
never returned in responses.

GitHub `400`/`422` errors are surfaced with their field-level details, so a
`Validation Failed` response becomes explicit, for example
`Validation Failed; config.url: invalid; events: ...`. The frontend shows this
as a titled error box with the HTTP status and one bullet per field-level
detail, instead of a single generic message.

## Workflow integration

Verified deliveries are queued in memory and processed by a background worker,
so no workflow work happens inside the HTTP handler. The worker:

1. Resolves the `webhook_subscriptions` row from the signed repository id, then
   the GitHub connection that created it (token validity is checked).
2. Asks the `workflows` module for workflows owned by that connection's user
   whose trigger matches the event. The module also evaluates the optional
   condition; the seeded **Branch is main** condition passes when
   `pull_request.base.ref` is `main`. The worker receives only a reaction name,
   never workflow SQL or catalog semantics.
3. Dispatches that name through a registry of pluggable reactions. The
   `reactions` module implements:
   - **Add comment** — posts `Hello World!` to
     `POST /repos/{owner}/{repo}/issues/{number}/comments`;
   - **Approve pull request** — submits an `APPROVE` review to
     `POST /repos/{owner}/{repo}/pulls/{number}/reviews`.

   Both use the user's OAuth token. Note that GitHub does not allow a user to
   approve their own pull request.

A workflow with no condition takes its true branch. Unknown conditions and
reactions are skipped. `push` is still identified and acknowledged, but the
seed has no push catalog action, so it matches no saved workflows.

To try the seeded chain, create the workflow with `POST /workflows` using the
catalog ids from `GET /node-catalog`: an **action** node with `catalogId` of
**On pull request**, a **condition** node with **Branch is main**, and a
**reaction** node with **Add comment** connected to the condition's `out-1`
handle with an edge from the action to the condition. The JWT user creating the
workflow must be the same user who connected GitHub and created the webhook.

The `webhook_subscriptions` table is created by the database init script. A
fresh database (or `docker compose down -v`) is needed to pick it up on an
existing volume.

## Frontend

The **Services** page shows a **Webhooks** button on the GitHub service row.
It is disabled until `GET /services/connections` reports an active GitHub
connection; the connection's account name is used as the default repository
owner. Opening the button shows a menu with:

- repository owner (editable, defaults to the connected GitHub login);
- repository name (required);
- an editable **Actions** string, defaulting to `"pull_request"` (Pull
  Request). Enter comma-separated events such as `"pull_request", "push"`;
  quotes are optional. Any event supported by the backend can be typed, so
  adding a new action does not require a frontend change.

The form validates the required fields, shows a loading state while posting to
`POST /services/github/webhooks`, and reports success (`webhook_id`) or the
backend error. It sends only `owner`, `repo` and `events`; the OAuth token is
never sent to the frontend and never included in the request body.

## Manual test

1. Start ngrok and configure `GITHUB_WEBHOOK_URL` / `GITHUB_WEBHOOK_SECRET`.
2. Register/login and connect GitHub through `/providers/oauth/github`.
3. `POST /services/github/webhooks` with the JWT in `Authorization: Bearer ...`.
4. Push a commit or open a pull request on the repository. GitHub sends a
   delivery to `/webhooks/github`; a valid signature returns `202`.
5. An invalid or missing signature returns `401` and the payload is not parsed.

Automated tests use mocked GitHub HTTP responses and SQLite:

```bash
cd application/backend/src
go test ./...
```

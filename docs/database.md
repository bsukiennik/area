# Database

This document describes the schema that is actually created by
`application/database/init/001_init.sql`. The script runs on the **first start of a fresh PostgreSQL
volume**; there is no migration tool at MVP, so later schema changes require a rebuilt volume or a manual
migration. For the component view and relationships, see `docs/architecture/overview.md` §4.

## Users

`users`

| Column | Type | Notes |
|---|---|---|
| `id` | `BIGINT` identity | primary key |
| `email` | `VARCHAR(255)` | unique, not null |
| `password_hash` | `VARCHAR(255)` | bcrypt hash, not null |
| `active` | `BOOLEAN` | default `true` |
| `role` | `VARCHAR(20)` | `user` or `admin`; default `user` |
| `created_at`, `updated_at` | `TIMESTAMPTZ` | default `CURRENT_TIMESTAMP`; `updated_at` maintained by trigger |

## Services and connections

`services`

| Column | Type | Notes |
|---|---|---|
| `id` | `BIGINT` identity | primary key |
| `name` | `VARCHAR(255)` | unique, not null; only `GitHub` is seeded at MVP |

`service_connections` — an OAuth connection between one user and one service.

| Column | Type | Notes |
|---|---|---|
| `id` | `BIGINT` identity | primary key |
| `user_id` | `BIGINT` | FK → `users(id)`, `ON DELETE CASCADE` |
| `service_id` | `BIGINT` | FK → `services(id)`, `ON DELETE CASCADE` |
| `external_account_id` | `VARCHAR(255)` | account id at the provider |
| `account_name` | `VARCHAR(255)` | display name / GitHub login |
| `access_token` | `TEXT` | OAuth access token (stored in plaintext) |
| `token_expires_at` | `TIMESTAMPTZ` | nullable expiry |
| `created_at`, `updated_at` | `TIMESTAMPTZ` | `updated_at` maintained by trigger |

`webhook_subscriptions` — an AREA-managed hook on one repository for one connection.

| Column | Type | Notes |
|---|---|---|
| `id` | `BIGINT` identity | primary key |
| `service_connection_id` | `BIGINT` | FK → `service_connections(id)`, `ON DELETE CASCADE` |
| `repository_id` | `BIGINT` | external repository id |
| `repository_name` | `VARCHAR(255)` | e.g. `owner/repo` |
| `webhook_id` | `BIGINT` | hook id returned by the provider |
| `created_at`, `updated_at` | `TIMESTAMPTZ` | `updated_at` maintained by trigger |

Constraint: unique `(service_connection_id, repository_id)` — at most one hook per repository per
connection. No credentials are stored here: the access token lives in `service_connections`, and the
webhook secret comes from the environment.

## Node catalog

Three structurally identical tables: `actions`, `conditions`, `reactions`.

| Column | Type | Notes |
|---|---|---|
| `id` | `BIGINT` identity | primary key |
| `created_at`, `updated_at` | `TIMESTAMPTZ` | `updated_at` maintained by trigger |
| `name` | `VARCHAR(20)` | unique per service |
| `description` | `VARCHAR(255)` | nullable |
| `service_id` | `BIGINT` | FK → `services(id)`, `ON DELETE CASCADE` |

Seeded GitHub rows: action `On pull request`; condition `Branch is main`; reactions `Add comment` and
`Approve pull request`.

## Workflows

`workflows`

| Column | Type | Notes |
|---|---|---|
| `id` | `BIGINT` identity | primary key |
| `created_at`, `updated_at` | `TIMESTAMPTZ` | `updated_at` maintained by trigger |
| `owner_id` | `BIGINT` | FK → `users(id)`, `ON DELETE CASCADE` |
| `name` | `VARCHAR(20)` | workflow name |
| `description` | `VARCHAR(255)` | nullable |
| `action_id` | `BIGINT` | FK → `actions(id)`, `ON DELETE CASCADE` (trigger) |
| `condition_id` | `BIGINT`, nullable | FK → `conditions(id)`, `ON DELETE CASCADE` |
| `reaction_true_id` | `BIGINT`, nullable | FK → `reactions(id)`, `ON DELETE CASCADE` |
| `reaction_false_id` | `BIGINT`, nullable | FK → `reactions(id)`, `ON DELETE CASCADE` |

Check constraint — exactly two valid shapes:

- `condition_id IS NULL`: `reaction_true_id` required and `reaction_false_id` must be null;
- `condition_id IS NOT NULL`: at least one of the two reactions required.

## Triggers and omitted tables

`set_updated_at()` is a PL/pgSQL function attached as a `BEFORE UPDATE` trigger to every table above.

There is **no** workflow-execution history table, and `refresh_tokens` is present only as commented-out
SQL. At MVP, hook de-duplication and execution state are in memory, not persisted (see
`docs/architecture/overview.md` §5.4 and `docs/change-analysis.md` CH-11).

## Relationship to the API

Routes that read or write these tables are listed in `docs/endpoints.md`; the authoritative list of
implemented routes is the served Swagger document (`application/backend/src/docs/`).

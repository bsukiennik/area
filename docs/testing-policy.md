# Testing policy

MVP version. Tests live in `application/backend/src` and use Go's standard `testing` package.

## Run them

```bash
cd application/backend/src
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet ./...
CGO_ENABLED=1 go test ./...
CGO_ENABLED=1 go test -v ./seed/...
CGO_ENABLED=1 go test -v ./workflows/...
```

`CGO_ENABLED=1` is needed for the SQLite test driver. Tests run on the host and in CI, not in
the runtime image.

## What we test

- `workflows/` — graph validation, trigger and condition matching, true/false branches, owner scoping.
- `auth/`, `health/`, `guard/`, `admin/` — register/login/JWT, active-user and admin-role guards, admin inspection without secrets, disable actions with audit actor/time, and the SYS-OBS execution-record link contract.
- `seed/` — idempotent service catalog and seeded administrator.
- `services/webhooks/` — signature verification, event normalization, delivery dedupe, async queue,
  webhook creation (duplicates, expired tokens), reaction dispatch, and a fake "Calendar" service
  proving a new service needs no core changes.
- `services/githubapi/`, `services/webhooks/github/`, `services/reactions/` — mocked GitHub calls,
  error mapping, and tokens/secrets never leaking into errors.

## Rules

- Use SQLite in `t.TempDir()`, `httptest` for HTTP, and fake secrets. Never call real GitHub or use real credentials in a test.
- Every behavior change gets a test with a success and a failure case. A bug fix gets a test that reproduces the bug.
- Run the three commands above before opening a PR. `docs/CONTRIBUTING.md` also requires one reviewer.

## CI

On every push and pull request, `.github/workflows/mirror.yml` runs build, vet and test (plus the
seed and workflow suites). A failure blocks the contribution and the mirror push on `main`.

## Not covered yet

- Frontend and mobile tests; only the backend is in CI.
- A test that Swagger matches the implementation (Milestone 3).
- A full end-to-end test against PostgreSQL and real GitHub; use the manual ngrok test in
  `docs/github-webhooks.md` and keep a recording.
- The "one reaction per branch" rule in `resolveGraph`.

## References

`docs/CONTRIBUTING.md`, `docs/architecture/overview.md` §6, `docs/github-webhooks.md`,
`docs/architecture/questions.md`.

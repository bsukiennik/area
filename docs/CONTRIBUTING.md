# Contributing to AREA

## Coding conventions

### Branches

Branches should be named ```"feature context"/"feature itself"```.

For example a branch for some architecture documentation about the backend should be named: ```docs/backend-architecture```.

### Commits

Each commit needs to follow our commit convention:

 - **feat**: New addition
 - **fix**: Bug fix
 - **ref**: Refactoring, improving current code
 - **imp**: Styling only improvements
 - **chore**: All "other" tasks (bumping versions, initialization)
 - **docs**: Documentation changes (Markdown)

The commit convention should be followed by a colon, as an example a commit about the creation a a database POC for postresql should be named: ```feat: postgresql database poc```

### Pull requests

When a main task is done on a branch it can be merge by creating a pull request, this pull request will need to be approved by at lest 1 contributor before being merged.

The name of each pull request should be clear and short, some more description can be added to explain the feature or change.

## Testing

Before opening a pull request, run `go build ./...`, `go vet ./...`, `go test ./...`, `go test -v ./seed/...` and `go test -v ./workflows/...` from
`application/backend/src`, and add a test for every changed behavior. CI runs the same
commands on every push and pull request and blocks the mirror push when they fail. The
conventions, test layout, coverage and known limits are described in
[docs/testing-policy.md](testing-policy.md).

# AREA

[![Main](https://github.com/bsukiennik/area/actions/workflows/images.yml/badge.svg?branch=main)](https://github.com/bsukiennik/area/actions/workflows/images.yml?query=branch%3Amain)

This project invole **Action** and the response **REAction**

The area project will use a [monolithic](docs/architecture/comparative.md) architecture.

For the stack, we will use:
- [react](docs/frontend/comparative.md) as the frontend
- [go](docs/backend/comparative.md) as the backend
- [postrgesql](docs/persistance/comparative.md) for the persistance
- [react-native](docs/mobile/comparative.md) for the mobile integration

> [!NOTE]
> Main repository URL: https://github.com/bsukiennik/area

## Start the project with docker

```bash
cp .env.example .env # only is needed
docker compose up --build
```

- Frontend: http://localhost:5173
- Backend: http://localhost:8080
- PostgreSQL: localhost:5432

To clear everything: `docker compose down -v`

## Deploy a published release

Every commit on `main` publishes tagged backend and frontend images to GHCR. A `v*` tag creates a release with the published image references and an installable Android APK.

Redeploy any earlier release with a single action:

```bash
gh workflow run deploy.yml -f tag=v1.2.3
```

Or locally, after logging in to the registry:

```bash
docker login ghcr.io
cp application/database/init/001_init.sql deploy/init.sql
ENV_FILE=.env bash scripts/deploy.sh v1.2.3
```

The script pulls the published images, verifies `/version` against the image labels, and restores the previous release automatically if the check fails.

# AREA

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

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

## Run on a Kubernetes cluster

The container-orchestration feature (SYS-K8S) has its own set of versioned manifests in
[`k8s/`](k8s/README.md). They deploy PostgreSQL, three interchangeable server replicas and two
web-client replicas, with configuration and secrets injected from cluster objects and a single
`area.local` entry point.

```bash
minikube start
minikube addons enable ingress
make -f k8s/Makefile images
make -f k8s/Makefile apply
echo "$(minikube ip)  area.local" | sudo tee -a /etc/hosts
```

Open http://area.local. The same document explains how to delete a server pod and keep the
product reachable, and how to diagnose a deliberately broken component with `kubectl`.

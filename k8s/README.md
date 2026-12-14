# SYS-K8S — Container orchestration

The whole AREA product is described by the manifests in this directory. They cover the four
Docker Compose services (PostgreSQL, server, web client), the stable in-cluster networking, a
single HTTP entry point, configuration and secrets. No application code change is required:
the probes are plain TCP checks and every setting is injected as an environment variable.

| File | Role |
| --- | --- |
| `configmap.yaml` | Non-sensitive settings (`PORT`, `FRONTEND_ORIGIN`, `VITE_API_URL`, public URLs, DB name/user) |
| `secret.yaml` | Sensitive values (DB password + `DATABASE_URL`, session/JWT signing keys, GitHub credentials) |
| `database.yaml` | PVC + PostgreSQL Deployment (1 replica, init SQL from the image) |
| `services.yaml` | ClusterIP Services named `db`, `backend`, `frontend` |
| `backend.yaml` | Server Deployment, **3 replicas**, startup/readiness/liveness probes |
| `frontend.yaml` | Web client Deployment, 2 replicas, probes |
| `ingress.yaml` | Entry point `http://area.local`: `/api/*` → server, everything else → web client |
| `kustomization.yaml` | One-command deployment (`kubectl apply -k k8s/`) |
| `Makefile` | Shortcuts for build / deploy / HA test / break / fix |

## 1. Prerequisites

* `kubectl` and Docker.
* A local cluster (commands below use **minikube**) or a managed cluster.
* An **nginx ingress controller** (the entry point is an Ingress):

```bash
minikube start
minikube addons enable ingress
```

For `kind`, create the cluster with host ports `80:80` / `443:443` and install ingress-nginx;
on a managed cluster use its ingress controller and set `spec.ingressClassName` accordingly.
If a cluster has no usable Ingress controller, expose the `frontend` Service as `NodePort` and
set `VITE_API_URL` in `area-config` to the address of the `backend` Service — that keeps the
same client/server split without the `/api` rewrite.

## 2. Build the images

The manifests use local image names (`area-database:latest`, `area-backend:latest`,
`area-frontend:latest`) with `imagePullPolicy: IfNotPresent`, so the images must exist **inside
the cluster's container runtime**:

```bash
make -f k8s/Makefile images
```

Equivalent minikube commands:

```bash
eval $(minikube docker-env)
docker build -t area-database:latest application/database
docker build -t area-backend:latest application/backend
docker build -t area-frontend:latest application/frontend
```

For `kind`: `kind load docker-image area-database:latest area-backend:latest area-frontend:latest`.
For a managed cluster: tag and push the three images to your registry and update the `image:`
fields in `database.yaml`, `backend.yaml` and `frontend.yaml`.

## 3. Deploy

```bash
kubectl apply -k k8s/
kubectl get pods,svc,ingress -o wide
kubectl rollout status deployment/area-backend
kubectl rollout status deployment/area-frontend
```

Wait for all pods to be `Running`/`Ready`. The database needs a few seconds to initialise the
volume; the server's init container waits for `db:5432` and its startup probe tolerates the
first `go run .` compilation.

## 4. Reach the product through the entry point

```bash
echo "$(minikube ip)  area.local" | sudo tee -a /etc/hosts
```

Open **http://area.local** in a browser. The Ingress routes:

* `/` and client-side routes → `frontend:5173` (unchanged paths, so Vite assets still load);
* `/api/login`, `/api/services`, `/api/workflows`, … → `backend:8080` with the `/api` prefix
  stripped (the Go routes have no `/api` prefix). `VITE_API_URL=/api` makes the web client use
  this same-origin path, so there is no CORS problem in the browser.

The backend also serves its OpenAPI UI at **http://area.local/api/swagger/index.html**.

## 5. Surviving the loss of one application instance

The server runs with `replicas: 3`; the Service only lists ready pods. Delete one pod and keep
using the product while Kubernetes replaces it:

```bash
kubectl get pods -l app=area-backend
POD=$(kubectl get pods -l app=area-backend -o jsonpath='{.items[0].metadata.name}')
kubectl delete pod "$POD"
kubectl get pods -l app=area-backend -w          # a new pod becomes Ready
curl -i http://area.local/api/swagger/index.html # still answered during the replacement
```

Rolling updates use `maxUnavailable: 1`, so the same guarantee holds during deployments.
`SESSION_SECRET` and `JWT_SECRET` are read from the shared `area-secrets` object, which is why
a login token issued by the deleted pod is still accepted by the surviving replicas.

## 6. Configuration and secrets

* `area-config` (ConfigMap) and `area-secrets` (Secret) are ordinary cluster objects, applied
  from this directory. Containers get them with `envFrom`; nothing sensitive is in a Dockerfile,
  an image layer or a committed container file.
* The committed Secret contains **harmless development placeholders**, not real credentials.
  Replace it in real environments without editing any image:

```bash
cat > secrets.env <<'EOF'
POSTGRES_PASSWORD=<strong-password>
DATABASE_URL=postgres://area:<strong-password>@db:5432/area?sslmode=disable
SESSION_SECRET=<random-string>
JWT_SECRET=<random-string>
GITHUB_ID=<oauth-app-id>
GITHUB_SECRET=<oauth-app-secret>
GITHUB_WEBHOOK_SECRET=<webhook-secret>
EOF
kubectl create secret generic area-secrets --from-env-file=./secrets.env \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl rollout restart deployment/area-backend deployment/area-db
```

Keep `secrets.env` out of git. Updating the cluster object is enough — no rebuild is needed.

The probes are TCP socket probes (`backend`, `frontend`) and `pg_isready` (`database`). They
verify that the process is listening; they do not add a `/health` endpoint and therefore do
not depend on the optional **SYS-HEALTH** or **SYS-SECRETS** features.

## 7. Diagnosing a deliberately broken component with the CLI

### Scenario A — wrong server image (`ImagePullBackOff`)

```bash
make -f k8s/Makefile break
# equivalent: kubectl set image deployment/area-backend backend=area-backend:does-not-exist
```

Diagnose, in this order:

```bash
kubectl get pods                                   # status: ImagePullBackOff / ErrImagePull
kubectl describe pod -l app=area-backend           # Events: "Failed to pull image ..."
kubectl get events --sort-by=.lastTimestamp | tail -20
kubectl rollout history deployment/area-backend     # the last revision caused the change
```

Fix by rolling back to the known-good image (or to the previous revision):

```bash
make -f k8s/Makefile fix
# or: kubectl rollout undo deployment/area-backend
kubectl rollout status deployment/area-backend
```

### Scenario B — database stopped (`CrashLoopBackOff`)

```bash
kubectl scale deployment/area-db --replicas=0
```

The server calls `log.Fatal` when it cannot open the database, so its pods restart. Diagnose:

```bash
kubectl get pods                                   # backend pods: CrashLoopBackOff, or stuck in Init:0/1
kubectl describe pod -l app=area-backend           # "Back-off restarting failed container"
kubectl logs -l app=area-backend --previous --tail=50   # "Unable to connect to database: ..."
kubectl get endpoints db                           # no ready address for the db Service
kubectl describe endpoints db                      # endpoints cleared by readiness
```

Recover:

```bash
kubectl scale deployment/area-db --replicas=1
kubectl rollout status deployment/area-db
kubectl get pods                                   # backend pods recover automatically
```

Useful general commands: `kubectl describe ingress`, `kubectl get endpoints`, `kubectl logs -f`,
`kubectl exec -it <pod> -- sh`, `kubectl get events --sort-by=.lastTimestamp`.

## 8. Clean up

```bash
make -f k8s/Makefile delete     # kubectl delete -k k8s/
```

On minikube, `minikube stop`/`minikube delete` removes the cluster; the PVC is released with the
namespace deletion. Remove the `area.local` line from `/etc/hosts` if you no longer need it.

# Convenience targets for the SYS-K8S defense.
# Run from the repository root:  make -f k8s/Makefile <target>
CLUSTER ?= minikube
HOST    ?= area.local

.PHONY: images apply delete status ingress-ip ha-test break fix logs

## Build the three images inside the cluster's Docker daemon (local clusters).
images:
	eval $$(minikube -p $(CLUSTER) docker-env) && \
	docker build -t area-database:latest application/database && \
	docker build -t area-backend:latest application/backend && \
	docker build -t area-frontend:latest application/frontend

## Deploy / remove every manifest.
apply:
	kubectl apply -k k8s/

delete:
	kubectl delete -k k8s/

## Show what is running and the entry point address.
status:
	kubectl get pods,svc,ingress -o wide
	@echo "Entry point: http://$(HOST)  (add $$(minikube -p $(CLUSTER) ip) $(HOST) to /etc/hosts)"

ingress-ip:
	minikube -p $(CLUSTER) ip

## Watch the self-healing demo: delete one server pod, replicas stay available.
ha-test:
	kubectl get pods -l app=area-backend
	@pod=$$(kubectl get pods -l app=area-backend -o jsonpath='{.items[0].metadata.name}'); \
	echo "Deleting $$pod ..."; kubectl delete pod $$pod; \
	kubectl get pods -l app=area-backend -w

## Deliberately break the server, then use kubectl to find out why (see README).
break:
	kubectl set image deployment/area-backend backend=area-backend:does-not-exist

fix:
	kubectl set image deployment/area-backend backend=area-backend:latest

logs:
	kubectl logs -l app=area-backend --tail=100 -f

# Chapter 05 - Infrastructure as Code and Containerized Go

The lab uses a local tag only inside a disposable kind cluster. A production
pipeline should push the image and promote its immutable registry digest.

## Test and build

```bash
go test ./...
docker build -t let-us-go-architect/order-api:chapter05-lab .
docker image inspect let-us-go-architect/order-api:chapter05-lab \
  --format 'user={{.Config.User}} entrypoint={{json .Config.Entrypoint}} id={{.Id}}'
```

## Deploy to kind

```bash
kind create cluster --name chapter05
kind load docker-image let-us-go-architect/order-api:chapter05-lab --name chapter05
kubectl --context kind-chapter05 apply -f deploy/order-api.yaml
kubectl --context kind-chapter05 rollout status deployment/order-api --timeout=90s
kubectl --context kind-chapter05 port-forward service/order-api 18080:80
```

In another terminal, request `http://127.0.0.1:18080/livez` and `/readyz`; both
should return HTTP 204. To exercise rollout gating, change the readiness path
to `/not-ready`, apply the manifest, and confirm rollout status times out while
the previous replicas remain available. Restore `/readyz` and confirm recovery.

## Validate the Terraform exercise

The `infra/` fixture uses Terraform's built-in `terraform_data` resource, so it
does not need cloud credentials or download a provider.

```bash
terraform -chdir=infra fmt -check
terraform -chdir=infra init -backend=false
terraform -chdir=infra validate
terraform -chdir=infra plan -out=chapter05.tfplan
terraform -chdir=infra apply chapter05.tfplan
terraform -chdir=infra state list
terraform -chdir=infra destroy -auto-approve
```

The local state exists only to make state behavior visible. Team environments
require an approved remote backend, access control, locking where supported,
and recovery procedures. The Kubernetes resource values are teaching defaults,
not capacity recommendations.

Delete the disposable cluster when finished:

```bash
kind delete cluster --name chapter05
```

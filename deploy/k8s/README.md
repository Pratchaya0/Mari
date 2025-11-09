# Kubernetes Manifests

Declarative manifests for running the Mari Wallet microservices in a Kubernetes cluster.

## Layout
- `dev/namespace.yaml` – project namespace.
- `dev/configmap.yaml` – shared configuration (ports, TTLs).
- `dev/secrets-example.yaml` – example secret; duplicate with real values.
- `dev/postgres.yaml` / `dev/redis.yaml` – data stores.
- `dev/mailhog.yaml` – SMTP sandbox for email verification.
- `dev/jaeger.yaml` – tracing backend (OTLP + Jaeger UI).
- `dev/*-deployment.yaml` – Deployments + Services for auth, qr, wallet, notification, gateway.

## Usage

```bash
kubectl apply -f dev/namespace.yaml
kubectl apply -f dev/secrets-example.yaml # edit values first!
kubectl apply -f dev/configmap.yaml
kubectl apply -f dev/postgres.yaml -f dev/redis.yaml -f dev/mailhog.yaml -f dev/jaeger.yaml
kubectl apply -f dev/auth-deployment.yaml -f dev/qr-deployment.yaml \
  -f dev/wallet-deployment.yaml -f dev/notification-deployment.yaml -f dev/gateway-deployment.yaml
```

## Secrets & Observability
- Secrets are injected via `mari-wallet-secrets`. Populate with production credentials (Postgres URL, Redis, SMTP).
- Services expose OTLP traces to `jaeger-collector` (`grpc:4317`, `http:4318`).
- Mailhog provides a UI (`kubectl port-forward svc/mailhog 8025:8025`) to inspect outbound emails.


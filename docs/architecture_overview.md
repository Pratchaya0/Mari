# Architecture Overview

## System Context
- **Mobile App (React Native):** iOS/Android client responsible for UI, email login flow, QR scanning/generation, and interacting with the public HTTP gateway.
- **Gateway Service (Go / REST):** Exposes REST endpoints (`/auth`, `/qr`) and orchestrates requests by calling downstream gRPC services.
- **Auth Service (Go / gRPC):** Owns user identity, magic-link generation, and token exchange.
- **QR Service (Go / gRPC):** Generates and decodes QR transaction payloads.
- **Future Services:** Wallet, transaction orchestration, notification, and compliance services will join the mesh as the product scope expands.
- **Blockchain Integrations:** Managed connectors to Ethereum (Infura/Alchemy/self-hosted) with planned abstraction for additional chains.
- **Support Services:** Email provider (magic links/OTP), notification service, observability stack (logs/metrics/traces), secrets vault (HashiCorp Vault or AWS Secrets Manager).

## Deployment Targets
- **Kubernetes (planned):** Production workloads orchestrated via managed K8s (AKS/EKS/GKE). For MVP, local Docker compose for dev; Helm charts planned for rollout.
- **Networking:** API behind load balancer with mTLS between services, public ingress via API gateway/WAF, separate VPC per environment.

## Service Breakdown (Current)
1. **Auth Service**
   - Generates email-based magic links and validates redemption tokens.
   - Persists tokens in Redis, records identities in Postgres, and can send via SMTP provider (Mailhog in dev).
2. **QR Service**
   - Encodes/decodes QR payment payloads with checksum, memo, expiry, and token metadata.
   - Stateless gRPC API designed for future custody validations.
3. **Wallet Service**
   - gRPC façade for balance queries, transaction history, and transfer initiation (stub ledger today; integrates with Postgres/chain next).
4. **Notification Service**
   - Abstracts email/push delivery; currently logs and routes through SMTP sandbox.
5. **Gateway Service**
   - Presents REST interface to mobile/web apps.
   - Translates HTTP requests to gRPC calls, handles error mapping and response formatting.

## Planned Services
- **Wallet Service:** Custodial ledger, blockchain connectivity, non-custodial utilities.
- **Notification Service:** Email/SMS/push delivery, webhook bridge.
- **Compliance/KYC:** Identity verification, transaction monitoring.

## Data Storage
- **Primary Database:** PostgreSQL with logical separation for auth identities and wallet ledgers.
- **Caching / Token Store:** Redis for magic-link tokens, session data, rate limiting, transaction queue state.
- **Object Storage:** Encrypted S3 bucket (or equivalent) for logs, signed transaction artifacts, backups.
- **Secrets Management:** Vault or AWS Secrets for API keys, encryption keys, environment secrets.

## Security Measures
- Mandatory TLS (1.2+) across clients and services.
- Encrypted at rest data (Postgres TDE, encrypted S3).
- Key management policy enforcing HSM usage for custodial keys; zero private key exposure to app logs.
- Rate limiting and anomaly detection (IP/device fingerprinting).
- Audit logging for all auth and fund movement events.

## Communication Protocols
- **External API:** REST first; GraphQL planned for aggregated queries.
- **Service-to-service:** gRPC over mTLS.
- **Eventing:** Kafka (or NATS) planned for asynchronous transaction updates, notifications.

## Environments
- **Dev:** Docker compose stack (`docker-compose.dev.yml`) bootstrapping gateway + gRPC services.
- **Stage:** Managed Postgres/Redis, testnet nodes, full auth/email integration.
- **Prod:** Hardened Kubernetes cluster, production blockchain endpoints, high-availability postgres.

## Observability
- Centralized logging (ELK/OpenSearch).
- Metrics via Prometheus + Grafana dashboards.
- Tracing with OpenTelemetry instrumentation across services (Jaeger all-in-one in dev, OTLP collector in staging/prod).


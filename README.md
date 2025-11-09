# Mari Wallet

Digital crypto wallet platform featuring email-based authentication, QR transaction flows, and mobile-first experience.

## Repository Layout
- `docs/`: product scope and architecture documentation.
- `proto/`: protobuf definitions and generated gRPC stubs.
- `services/`
  - `auth/`: magic-link microservice (gRPC).
  - `qr/`: QR payload microservice (gRPC).
  - `wallet/`: balance + transactions microservice (gRPC stub today).
  - `notification/`: outbound messaging microservice (gRPC).
  - `gateway/`: REST edge service bridging to gRPC.
- `mobile/`: React Native (Expo) application scaffold.
- `deploy/k8s/`: Kubernetes manifests for dev/staging clusters.

## Prerequisites
- Go 1.22+
- Node.js 18+ (for mobile app)
- Docker (for local microservice stack)

## Development Workflow
1. **Bootstrap workspace**
   ```bash
   go work sync
   ```

2. **Run services locally**
   ```bash
   # auth service
   cd services/auth
   go run ./cmd/authsvc

   # qr service
   cd services/qr
   go run ./cmd/qrsrv

   # wallet service (in-memory ledger stub)
   cd services/wallet
   go run ./cmd/walletsvc

   # notification service (logger + SMTP)
   cd services/notification
   go run ./cmd/notsvc

   # gateway (needs downstream gRPC services running)
   cd services/gateway
   go run ./cmd/gateway
   ```
   REST endpoints exposed via gateway:
   - `GET /healthz`
   - `POST /auth/magic-link`
   - `POST /qr/payment`
   - `POST /qr/decode`
   - `GET /wallet/balance?user_id=...`
   - `GET /wallet/transactions?user_id=...&page_size=50`
   - `POST /notifications/email`
   - `POST /notifications/push`

3. **Run entire stack with Docker**
   ```bash
   docker compose -f docker-compose.dev.yml up --build
   ```
   Components: Postgres, Redis, Mailhog, Jaeger, Auth, QR, Wallet, Notification, Gateway.

4. **Mobile App**
   ```bash
   cd mobile
   pnpm install
   pnpm start
   ```

## Roadmap
- Harden persistence and ledgers (Redis/Postgres HA, migrations, key management).
- Replace logger/SMTP sandbox with production notification providers and queuing.
- Integrate mobile flows with new gateway routes (send/receive, history, notifications).
- Expand Kubernetes assets into Helm charts + GitOps, add observability pipelines and service mesh.


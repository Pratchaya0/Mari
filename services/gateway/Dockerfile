# syntax=docker/dockerfile:1.7

FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.work .
COPY proto ./proto
COPY services/auth/go.mod ./services/auth/go.mod
COPY services/auth/go.sum ./services/auth/go.sum
COPY services/qr/go.mod ./services/qr/go.mod
COPY services/qr/go.sum ./services/qr/go.sum
COPY services/gateway ./services/gateway

WORKDIR /src/services/gateway
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/gateway ./cmd/gateway

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/gateway /usr/bin/gateway
EXPOSE 8080
ENTRYPOINT ["/usr/bin/gateway"]


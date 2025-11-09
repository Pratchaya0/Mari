# syntax=docker/dockerfile:1.7

FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.work .
COPY proto ./proto
COPY services/auth ./services/auth

WORKDIR /src/services/auth
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/authsvc ./cmd/authsvc

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/authsvc /usr/bin/authsvc
EXPOSE 50051
ENTRYPOINT ["/usr/bin/authsvc"]


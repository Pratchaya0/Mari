# syntax=docker/dockerfile:1.7

FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.work .
COPY proto ./proto
COPY services/wallet ./services/wallet

WORKDIR /src/services/wallet
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/walletsvc ./cmd/walletsvc

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/walletsvc /usr/bin/walletsvc
EXPOSE 50053
ENTRYPOINT ["/usr/bin/walletsvc"]


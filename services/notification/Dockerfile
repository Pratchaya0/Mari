# syntax=docker/dockerfile:1.7

FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.work .
COPY proto ./proto
COPY services/notification ./services/notification

WORKDIR /src/services/notification
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/notsvc ./cmd/notsvc

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/notsvc /usr/bin/notsvc
EXPOSE 50054
ENTRYPOINT ["/usr/bin/notsvc"]


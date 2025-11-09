# syntax=docker/dockerfile:1.7

FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.work .
COPY proto ./proto
COPY services/qr ./services/qr

WORKDIR /src/services/qr
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/qrsrv ./cmd/qrsrv

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/qrsrv /usr/bin/qrsrv
EXPOSE 50052
ENTRYPOINT ["/usr/bin/qrsrv"]


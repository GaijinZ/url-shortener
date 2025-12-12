# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/api ./cmd/api
COPY internal ./internal
COPY pkg/redis ./pkg/redis
COPY utils ./utils

RUN CGO_ENABLED=0 GOOS=linux go build -o /api/bin/api ./cmd/api

FROM alpine:latest

COPY --from=builder /api/bin/api /api
EXPOSE 9000
ENTRYPOINT ["/api"]
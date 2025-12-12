# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/cli ./cmd/cli
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /cli/bin/cli ./cmd/cli

FROM alpine:latest

COPY --from=builder /cli/bin/cli /cli

ENTRYPOINT ["/cli"]
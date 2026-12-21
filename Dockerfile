# Этап 1. Сборка Go-приложения
FROM golang:1.27.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

ARG SERVICE

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" \
    -o /app/service ./cmd/${SERVICE}


# Этап 2. Запуск приложения
FROM alpine:3.22

WORKDIR /app

RUN addgroup -S seals && \
    adduser -S seals -G seals

COPY --from=builder /app/service /app/service

COPY --from=builder /app/config.docker.yaml /app/config.yaml

COPY --from=builder /app/internal/pb/swagger /app/internal/pb/swagger

USER seals

ENTRYPOINT ["/app/service"]
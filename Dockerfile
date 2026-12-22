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


# Swagger UI нужен в браузере даже без доступа к CDN на защите.
FROM node:22-alpine AS swagger
WORKDIR /ui
RUN npm install --ignore-scripts --no-audit --no-fund swagger-ui-dist@5.17.14

# Запуск приложения
FROM alpine:3.22

WORKDIR /app

RUN addgroup -S seals && \
    adduser -S seals -G seals

COPY --from=builder /app/service /app/service

COPY --from=builder /app/config.docker.yaml /app/config.yaml

COPY --from=builder /app/internal/pb/swagger /app/internal/pb/swagger

COPY --from=swagger /ui/node_modules/swagger-ui-dist/swagger-ui.css /ui/node_modules/swagger-ui-dist/swagger-ui-bundle.js /ui/node_modules/swagger-ui-dist/LICENSE /app/swagger-ui/
ENV SWAGGER_UI_DIR=/app/swagger-ui

USER seals

ENTRYPOINT ["/app/service"]

# Multi-stage build для movie-service

# Stage 1: Builder
FROM golang:1.23.0-alpine AS builder

WORKDIR /app

# Установка зависимостей для сборки
RUN apk add --no-cache git ca-certificates tzdata

# Копируем go.mod и go.sum из корня проекта
COPY go.mod go.sum ./
COPY shared/ ./shared/

# Копируем весь проект (нужен для монорепо)
COPY . .

# Собираем бинарник movie-service
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/movie-service \
    ./services/movie-service/cmd/server

# Stage 2: Runtime
FROM alpine:3.18

WORKDIR /app

# Установка runtime зависимостей
RUN apk add --no-cache ca-certificates tzdata

# Копируем бинарник из builder
COPY --from=builder /app/movie-service /app/movie-service

# Копируем миграции
COPY --from=builder /app/services/movie-service/migrations /app/migrations

# Создаем непривилегированного пользователя
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser && \
    chown -R appuser:appuser /app

USER appuser

# Expose порт
EXPOSE 8080

# Проверка здоровья
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Запуск сервиса
ENTRYPOINT ["/app/movie-service"]

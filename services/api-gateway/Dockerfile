# Build stage
FROM golang:1.25.3-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/
COPY services/api-gateway/ ./services/api-gateway/

ENV GOPROXY=https://proxy.golang.org,direct
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api-gateway ./services/api-gateway/cmd/server

# Финальная стадия
FROM alpine:latest

# Установка зависимостей времени выполнения
RUN apk --no-cache add ca-certificates tzdata

# Создание пользователя без root прав
RUN addgroup -g 1001 -S gateway && \
    adduser -u 1001 -S gateway -G gateway

# Установка рабочей директории
WORKDIR /app

# Копирование бинарного файла из стадии сборки
COPY --from=builder /app/api-gateway .

# Изменение владельца на пользователя без root прав
RUN chown -R gateway:gateway /app

# Переключение на пользователя без root прав
USER gateway

# Открытие порта
EXPOSE 8080

# Проверка здоровья
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Запуск приложения
CMD ["./api-gateway"]

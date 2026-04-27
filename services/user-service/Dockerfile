# Стадия сборки
FROM golang:1.23.0-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/
COPY services/user-service/ ./services/user-service/

ENV GOPROXY=https://proxy.golang.org,direct
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o user-service ./services/user-service/cmd/server

# Финальная стадия
FROM alpine:latest

# Установка зависимостей времени выполнения
RUN apk --no-cache add ca-certificates tzdata

# Создание пользователя без root прав
RUN addgroup -g 1001 -S appgroup && \
    adduser -S appuser -u 1001 -G appgroup

# Установка рабочей директории
WORKDIR /app

# Копирование бинарного файла из стадии сборки
COPY --from=builder /app/user-service .

# Изменение владельца на пользователя без root прав
RUN chown -R appuser:appgroup /app

# Переключение на пользователя без root прав
USER appuser

# Открытие порта
EXPOSE 8080

# Проверка здоровья
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Запуск приложения
CMD ["./user-service"]

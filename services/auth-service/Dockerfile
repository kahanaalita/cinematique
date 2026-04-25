# Стадия сборки
FROM golang:1.25.3-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/
COPY services/auth-service/ ./services/auth-service/

ENV GOPROXY=https://proxy.golang.org,direct
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./services/auth-service/cmd/main.go

# Стадия выполнения
FROM alpine:latest

# Установка ca-certificates для HTTPS запросов
RUN apk --no-cache add ca-certificates

# Создание пользователя для безопасности
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

# Копирование бинарного файла из build stage
COPY --from=builder /app/main .

# Изменение владельца файлов
RUN chown -R appuser:appgroup /app

# Переключение на пользователя appuser
USER appuser

# Открытие порта
EXPOSE 8080

# Запуск приложения
CMD ["./main"]

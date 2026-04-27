# Этап сборки
FROM golang:1.23.0-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Копируем root go.mod и общий код
COPY go.mod go.sum ./
COPY shared/ ./shared/

# Копируем код сервиса
COPY services/recommendation-service/ ./services/recommendation-service/

# Собираем из корневой директории
ENV GOPROXY=https://proxy.golang.org,direct
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./services/recommendation-service/cmd/server

# Этап выполнения
FROM alpine:latest

RUN apk --no-cache add ca-certificates

RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/main .

RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

CMD ["./main"]

# Стадия сборки
FROM golang:1.25.3-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/
COPY services/analytics-service/ ./services/analytics-service/

ENV GOPROXY=https://proxy.golang.org,direct
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./services/analytics-service/cmd/server

# Стадия выполнения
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

FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY docker .

# Статическая сборка — важно для scratch/distroless, и в alpine не помешает
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o app .

FROM alpine:3.20

# Создаём non-root юзера и группу с фиксированными UID/GID
RUN addgroup -g 10001 -S appgroup && \
    adduser -u 10001 -S appuser -G appgroup

# ca-certificates нужны если приложение ходит в HTTPS наружу
RUN apk add --no-cache ca-certificates && \
    update-ca-certificates

WORKDIR /app

# Копируем бинарник и сразу выставляем владельца
COPY --from=builder --chown=appuser:appgroup /app/app .

# Переключаемся на non-root юзера
USER appuser:appgroup

EXPOSE 8080
CMD ["./app"]
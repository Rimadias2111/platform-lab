FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go build -o app .

FROM alpine:3.20
WORKDIR /
COPY --from=builder /app/app .

EXPOSE 8080
CMD ["./app"]

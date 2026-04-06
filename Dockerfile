FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bot cmd/bot/main.go

FROM alpine:3.21

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bot .

ENV TELEGRAM_BOT_TOKEN=""
ENV DATABASE_DSN="lifeos.db"
ENV LOG_LEVEL="info"

VOLUME ["/app/data"]

EXPOSE 8080

CMD ["./bot"]

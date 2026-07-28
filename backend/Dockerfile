FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o api_server cmd/api/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o seed_db cmd/seed/main.go

FROM alpine:latest

RUN apk add --no-cache docker-cli

WORKDIR /app

COPY --from=builder /app/api_server .
COPY --from=builder /app/seed_db .
COPY --from=builder /app/.env .

EXPOSE 8040

CMD ["./api_server"]

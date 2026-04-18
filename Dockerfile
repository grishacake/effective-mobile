FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build -o /subscriptions-service ./cmd/app

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /subscriptions-service /app/subscriptions-service
COPY migrations /app/migrations
COPY swagger /app/swagger

EXPOSE 8080

CMD ["/app/subscriptions-service"]

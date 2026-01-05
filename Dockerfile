# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o task-pool ./cmd/task-pool

# Runtime stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates \
    && addgroup -S app \
    && adduser -S app -G app

USER app
WORKDIR /home/app

COPY --from=builder /app/task-pool .

EXPOSE 8080

ENV WORKERS=5
ENV POOL_SIZE=10
ENV PORT=8080

CMD ["./task-pool"]

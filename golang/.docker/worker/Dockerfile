# .docker/worker/Dockerfile — RabbitMQ Worker（多階段建置 + 非 root；vendored）
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -ldflags="-s -w" -o /app/worker ./cmd/worker

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/worker /worker
USER nobody
ENTRYPOINT ["/worker"]

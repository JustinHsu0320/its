# .docker/api/Dockerfile — Gin API（多階段建置 + 非 root；AGENT_SKILL_BACKEND.md §11.1 / §12.1 vendored）
# 以 vendored 相依建置（-mod=vendor），container build 不需網路、可重現。
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -ldflags="-s -w" -o /app/server ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget
COPY --from=builder /app/server /server
# golang-migrate file:///migrations 來源（api 啟動時自動 up）。
COPY --from=builder /app/migrations /migrations
USER nobody
EXPOSE 8080
ENTRYPOINT ["/server"]

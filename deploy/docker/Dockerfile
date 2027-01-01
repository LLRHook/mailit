# syntax=docker/dockerfile:1
# Build stage
FROM golang:1.27.5-alpine3.25 AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
ENV GOTOOLCHAIN=local
RUN go mod download && go mod verify

COPY cmd/ ./cmd/
COPY internal/ ./internal/
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -mod=readonly -ldflags="-s -w -X main.Version=${VERSION}" -o /mailit ./cmd/mailit

# Runtime stage
FROM alpine:3.25

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S mailit && adduser -S mailit -G mailit && \
    mkdir -p /data/attachments && chown -R mailit:mailit /data

WORKDIR /app

COPY --from=builder /mailit /usr/local/bin/mailit
COPY db/migrations /app/db/migrations
COPY config/mailit.example.yaml /etc/mailit/mailit.yaml

USER mailit

EXPOSE 8080 25 587

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost:8080/healthz || exit 1

ENTRYPOINT ["mailit"]
CMD ["serve", "--config", "/etc/mailit/mailit.yaml"]

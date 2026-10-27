# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /flashkv-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /flashkv-client ./cmd/client

# Runtime stage
FROM alpine:3.20

WORKDIR /app

RUN mkdir -p /app/snapshots

COPY --from=builder /flashkv-server /app/flashkv-server
COPY --from=builder /flashkv-client /app/flashkv-client

EXPOSE 6379

ENV FLASHKV_ADDR=":6379"
ENV FLASHKV_SNAPSHOT_PATH="/app/snapshots/dump.json"
ENV FLASHKV_AUTOSAVE_INTERVAL="30s"
ENV FLASHKV_MAX_KEYS="0"

CMD ["/app/flashkv-server"]

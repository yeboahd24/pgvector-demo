# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache deps before copying source — layer invalidates only when go.mod changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM alpine:3.19

# ca-certificates needed for HTTPS calls to HuggingFace API.
RUN apk --no-cache add ca-certificates

COPY --from=builder /bin/api /bin/api

ENTRYPOINT ["/bin/api"]

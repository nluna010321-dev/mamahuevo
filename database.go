# ============================================================
# Stage 1: Build
# ============================================================
FROM golang:1.25.6-alpine AS builder

ENV CGO_ENABLED=0
ENV GOOS=linux

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o example-backend .

# ============================================================
# Stage 2: Runtime
# ============================================================
FROM alpine:3

WORKDIR /app

COPY --from=builder /app/example-backend .
COPY --from=builder /app/rbac_model.conf .

EXPOSE 8080

CMD ["./example-backend"]

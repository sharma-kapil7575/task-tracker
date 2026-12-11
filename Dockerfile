# Stage 1: Build binary
FROM golang:1.26.3-alpine AS builder

WORKDIR /app

# Cache dependencies first (now includes go.sum)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and build static Linux binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api

# Stage 2: Lightweight runtime image
FROM alpine:latest

# Install tzdata & ca-certificates so MYSQL_DSN loc=Local works cleanly
RUN apk --no-cache add tzdata ca-certificates

WORKDIR /root/

# Copy only the compiled binary from builder
COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
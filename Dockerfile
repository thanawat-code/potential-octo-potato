# syntax=docker/dockerfile:1

ARG GO_VERSION=1.22
ARG ALPINE_VERSION=3.20

# Stage 1: Build the Go binary
FROM golang:${GO_VERSION}-alpine AS builder

# Install dependencies needed for prisma and building
RUN apk add --no-cache git nodejs npm

WORKDIR /build

# Cache modules
COPY go.mod go.sum* ./
RUN go mod download || true # Ignore failure if no go.sum yet

# Copy source and prisma schema
COPY . .

# Generate Prisma Client
RUN npx prisma generate

# Build a static binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server cmd/server/main.go

# Stage 2: Minimal runtime image
FROM alpine:${ALPINE_VERSION}

# Install Node.js for Prisma CLI (needed for db push at runtime entrypoint)
# Also add ca-certificates for HTTPS calls
RUN apk add --no-cache nodejs npm ca-certificates

# Create non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/server /app/server

# Copy Prisma schema and generated files (needed for db push entrypoint)
COPY --from=builder /build/prisma /app/prisma
COPY --from=builder /build/package.json /app/package.json* ./
# We need to install prisma locally so npx prisma db push works in the runtime image
RUN npm install prisma@latest

RUN chown -R appuser:appgroup /app

USER appuser

# Expose the application port (will be overridden by docker-compose)
EXPOSE 8080

# Entrypoint is handled in docker-compose.yml to run migrations first
CMD ["/app/server"]

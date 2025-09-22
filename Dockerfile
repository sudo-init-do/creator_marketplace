# -------- Builder stage --------
FROM golang:1.24.4-alpine AS builder

WORKDIR /src

# Install build deps
RUN apk add --no-cache git build-base

# Download modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build API binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/server ./cmd/server

# -------- Runtime stage --------
FROM alpine:latest

WORKDIR /app
RUN apk add --no-cache ca-certificates bash

# Copy API binary
COPY --from=builder /bin/server /app/server

# Copy init.sql just for reference (not needed for Postgres auto-init)
# But it doesn’t hurt if we want it available inside the API container
COPY init.sql /app/init.sql

EXPOSE 8081
CMD ["/app/server"]

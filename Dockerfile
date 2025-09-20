# Stage 1: Build
FROM golang:1.24.4-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git build-base

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build directly to /bin/server
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/server ./cmd/server
RUN ls -lh /bin/server && file /bin/server

# Stage 2: Runtime
FROM gcr.io/distroless/base-debian12

COPY --from=builder /bin/server /server

EXPOSE 8081
ENTRYPOINT ["/server"]

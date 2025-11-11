FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY main.go ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o dbsync .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary dari builder
COPY --from=builder /app/dbsync .

# Create queries directory
RUN mkdir -p /app/queries

CMD ["./dbsync"]
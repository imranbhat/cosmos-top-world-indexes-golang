FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go.mod first
COPY go.mod ./

# Copy source code
COPY . .

# Download dependencies and build
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /ingestion ./cmd/ingestion
RUN CGO_ENABLED=0 GOOS=linux go build -o /analytics ./cmd/analytics
RUN CGO_ENABLED=0 GOOS=linux go build -o /gateway ./cmd/gateway

# Ingestion image
FROM alpine:3.19 AS ingestion
RUN apk --no-cache add ca-certificates
COPY --from=builder /ingestion /ingestion
EXPOSE 9091
CMD ["/ingestion"]

# Analytics image
FROM alpine:3.19 AS analytics
RUN apk --no-cache add ca-certificates
COPY --from=builder /analytics /analytics
EXPOSE 9092
CMD ["/analytics"]

# Gateway image
FROM alpine:3.19 AS gateway
RUN apk --no-cache add ca-certificates
COPY --from=builder /gateway /gateway
EXPOSE 9093
CMD ["/gateway"]

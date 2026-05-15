# Stage 1 — Build the Go binary
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o url-shortener ./cmd/url-shortener

# Stage 2 — Run the binary in a minimal image
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/url-shortener .
COPY config/ config/
EXPOSE 8080
CMD ["./url-shortener", "--config=config/local.yaml"]
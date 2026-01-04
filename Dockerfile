# Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY . .

RUN go mod download
# Build for Linux (important!)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o library-api ./cmd/api/main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/library-api .

EXPOSE 8080

CMD ["./library-api"]


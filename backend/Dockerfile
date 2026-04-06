# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /build

# Copy backend files
COPY backend/go.mod backend/go.sum ./

# Download dependencies
RUN go mod download

# Copy backend source code
COPY backend/ .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /build/main .

# Copy frontend files from root
COPY index.html app.html tur.html ./
COPY app.js i18n.js data.js style.css ./
COPY pages/ ./pages/
COPY web/ ./web/

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./main"]
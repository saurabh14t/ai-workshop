# Multi-stage Dockerfile for building both frontend and backend into one image

# Stage 1: Build Frontend
FROM node:18-alpine AS frontend-builder

WORKDIR /app/frontend

# Copy package files first for better layer caching
COPY frontend/package*.json ./
RUN npm ci

# Copy all frontend files including tsconfig files
# This ensures tsconfig.node.json is included for the build
COPY frontend/ ./

# Verify required files exist (helpful for debugging Cloud Build issues)
RUN ls -la tsconfig*.json || echo "Warning: tsconfig files check"

# Build the application
RUN npm run build

# Stage 2: Build Backend
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app/backend

# Copy go mod files first
COPY backend/go.mod ./
COPY backend/go.sum* ./

# Download dependencies
RUN go mod download

# Copy source code
COPY backend/ ./

# Generate go.sum and build
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Stage 3: Final Production Image
FROM alpine:latest

# Install nginx and ca-certificates
RUN apk --no-cache add nginx ca-certificates

WORKDIR /app

# Copy backend binary
COPY --from=backend-builder /app/backend/main /app/backend/main

# Copy frontend build
COPY --from=frontend-builder /app/frontend/dist /usr/share/nginx/html

# Copy nginx configuration
COPY nginx-combined.conf /etc/nginx/conf.d/default.conf

# Create startup script
RUN echo '#!/bin/sh' > /app/start.sh && \
    echo 'set -e' >> /app/start.sh && \
    echo '' >> /app/start.sh && \
    echo '# Start backend in background' >> /app/start.sh && \
    echo '/app/backend/main &' >> /app/start.sh && \
    echo '' >> /app/start.sh && \
    echo '# Wait for backend to be ready' >> /app/start.sh && \
    echo 'sleep 2' >> /app/start.sh && \
    echo '' >> /app/start.sh && \
    echo '# Start nginx in foreground' >> /app/start.sh && \
    echo 'exec nginx -g "daemon off;"' >> /app/start.sh && \
    chmod +x /app/start.sh

EXPOSE 8080

# Use PORT environment variable for Cloud Run compatibility
ENV PORT=8080
ENV BACKEND_PORT=8081

# Start both services
CMD ["/app/start.sh"]


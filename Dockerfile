FROM docker.io/library/golang:1.25-alpine AS frontend-builder

RUN apk add --no-cache git nodejs npm

WORKDIR /build/frontend

# Copy frontend files
COPY frontend/ ./

# Install and build frontend
RUN npm install && npm run build

FROM docker.io/library/golang:1.25-alpine AS backend-builder

RUN apk add --no-cache git

WORKDIR /build

# Copy Go module files
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy backend source
COPY backend/ ./

# Build Go binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM docker.io/library/alpine:3.19

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Create directory for static files
RUN mkdir -p /app/frontend

# Copy Go binary from backend-builder
COPY --from=backend-builder /build/server /app/server

# Copy frontend dist from frontend-builder
COPY --from=frontend-builder /build/frontend/dist /app/frontend/dist

EXPOSE 8080

ENV SERVER_PORT=8080 \
    STATIC_PATH=/app/frontend/dist \
    LOG_LEVEL=info \
    LOG_FORMAT=stdout

ENTRYPOINT ["/app/server"]
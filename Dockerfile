# Stage 1: Build Frontend (Vue 3 + Vuetify 3)
FROM node:20-alpine AS frontend-builder
WORKDIR /frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build Backend (Go 1.26 Pure Go binary)
FROM golang:1.26-alpine AS backend-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/capsule_app .

# Stage 3: Runtime Image
FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && mkdir -p /data

ENV PORT=3000 \
    SQLITE_PATH=/data/capsule_tracker.db \
    TZ=America/Mexico_City

COPY --from=backend-builder /out/capsule_app /app/capsule_app
COPY --from=frontend-builder /frontend/dist /app/frontend/dist
COPY knowledge_base /app/knowledge_base

EXPOSE 3000

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=5 \
  CMD sh -c 'wget -qO- "http://127.0.0.1:${PORT:-3000}/health" >/dev/null || exit 1'

CMD ["/app/capsule_app"]

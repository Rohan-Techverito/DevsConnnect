# syntax=docker/dockerfile:1

# --- frontend (React/Vite) ---------------------------------------------------
FROM node:20-bookworm AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# --- Go backend --------------------------------------------------------------
FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
    && mkdir -p /out/uploads

# --- runtime -----------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/server /app/server
COPY --from=frontend /src/frontend/dist /app/frontend/dist
COPY --chown=nonroot:nonroot --from=build /out/uploads /data/uploads

ENV PORT=5000 \
    UPLOADS_DIR=/data/uploads \
    FRONTEND_DIR=/app/frontend/dist

USER nonroot:nonroot
EXPOSE 5000
ENTRYPOINT ["/app/server"]

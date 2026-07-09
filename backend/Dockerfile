FROM golang:1.20-bookworm AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -o /app/yulai-canvas-backend ./cmd/server

FROM debian:bookworm-slim

WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build /app/yulai-canvas-backend /app/yulai-canvas-backend
ENV SERVER_PORT=1800
EXPOSE 1800
CMD ["/app/yulai-canvas-backend"]

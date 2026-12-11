# syntax=docker/dockerfile:1

FROM docker.io/library/golang:1.22-bookworm AS dev

WORKDIR /app

# Install minimal tooling useful during development.
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    && rm -rf /var/lib/apt/lists/*

# Pre-download modules for faster startup (cached when go.mod/go.sum unchanged).
COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8080

# Default: run the CLI server with file-watch reload.
CMD ["go", "run", "./cmd/lokago", "serve", "--addr", ":8080", "--watch"]


FROM docker.io/library/golang:1.22-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/lokago ./cmd/lokago \
    && CGO_ENABLED=0 GOOS=linux go build -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot AS runtime

WORKDIR /app

COPY --from=builder /out/app /app/app
COPY --from=builder /out/lokago /app/lokago
COPY --from=builder /src/config /app/config
COPY --from=builder /src/public /app/public
COPY --from=builder /src/.env.example /app/.env.example

# Default envs (can be overridden).
ENV APP_ENV=production
ENV APP_PORT=8080

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/app/app"]

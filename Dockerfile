# Build the service with the Go version declared by the repository.
FROM golang:1.23-alpine AS build

WORKDIR /src

COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/platform-api \
    ./cmd/platform-api

# Minimal non-root runtime image.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build --chown=nonroot:nonroot /out/platform-api /platform-api

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/platform-api"]

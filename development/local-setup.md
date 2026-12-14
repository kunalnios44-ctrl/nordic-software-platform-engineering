# Local development setup

## Prerequisites

- Go 1.23 or a compatible newer Go toolchain.
- Git.
- A terminal with access to this repository.

## Get the source

```sh
git clone https://github.com/kunalnios44-ctrl/nordic-software-platform-engineering.git
cd nordic-software-platform-engineering
```

## Verify the Go module

```sh
go version
go mod download
go test ./...
go vet ./...
```

Run these commands from the repository root. A successful dependency download does not replace the test and vet checks.

## Run the API locally

The current executable is `cmd/platform-api`. Its default listen address is `:8080`.

```sh
APP_ENV=development LOG_LEVEL=debug HTTP_ADDR=:8080 go run ./cmd/platform-api
```

The process handles interrupt and termination signals and attempts a graceful HTTP server shutdown.

## Configuration

The application reads configuration from environment variables:

| Variable | Default | Notes |
| --- | --- | --- |
| `SERVICE_NAME` | `platform-api` | Service identity used by logging. |
| `APP_ENV` | `development` | Allowed values: `development`, `staging`, `production`. |
| `HTTP_ADDR` | `:8080` | Must include a valid TCP port. |
| `LOG_LEVEL` | `info` | Logging level passed to the logger. |
| `HTTP_READ_TIMEOUT` | `10s` | Go duration syntax. |
| `HTTP_WRITE_TIMEOUT` | `15s` | Go duration syntax. |
| `SHUTDOWN_TIMEOUT` | `10s` | Graceful shutdown deadline. |
| `PLATFORM_AUTH_TOKEN` | empty | Required in production; minimum 16 characters. |
| `SECURITY_SCAN_INTERVAL` | `30s` | Parsed as a positive Go duration by configuration validation. |

Malformed duration values cause startup configuration loading to fail; they are not silently replaced with defaults.

For local development, keep secrets out of source control. The repository ignores local `.env` files; do not commit credentials.

## Container build

A production-oriented multi-stage Dockerfile is provided:

```sh
docker build -t nordic-platform-api:local .
```

The runtime image uses a non-root user. See [deployment.md](../operations/deployment.md) for the container run procedure.

## Troubleshooting

- If startup reports an invalid environment, check `APP_ENV` and `HTTP_ADDR`.
- If startup reports an invalid duration, use Go duration syntax such as `10s`, `2m`, or `1h`.
- In production mode, provide `PLATFORM_AUTH_TOKEN` with at least 16 characters through a secret manager or runtime secret injection.

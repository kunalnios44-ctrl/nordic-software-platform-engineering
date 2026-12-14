# Deployment

This guide documents the deployment path currently supported by the repository: building and running the `platform-api` container from the root Dockerfile.

## Build the image

Run from the repository root:

```sh
docker build --pull -t nordic-platform-api:${GIT_COMMIT:-local} .
```

The Dockerfile builds `./cmd/platform-api` with the Go version declared by `go.mod`, then copies the static binary into a distroless Debian runtime image. The runtime is configured to run as the non-root `nonroot` user and exposes port 8080.

For reproducible releases, use an immutable source revision and publish the resulting image under an immutable tag or digest. Record the source commit and image digest in the release record.

## Configure the runtime

At minimum, set the production environment and inject an authentication token securely:

```sh
APP_ENV=production
HTTP_ADDR=:8080
PLATFORM_AUTH_TOKEN=<injected-secret>
```

The production token must contain at least 16 characters. Do not place real credentials in shell history, image layers, Docker build arguments, repository files, or deployment manifests committed to source control. Use the secret-management facility of the target runtime.

Other supported settings and defaults are documented in [local-setup.md](../development/local-setup.md).

## Run the container

For a local smoke run, supply the token through your shell environment:

```sh
docker run --rm \
  --publish 8080:8080 \
  --env APP_ENV=production \
  --env PLATFORM_AUTH_TOKEN \
  nordic-platform-api:local
```

This command assumes `PLATFORM_AUTH_TOKEN` is already exported in the invoking shell. Adapt port mapping, resource limits, restart policy, networking, and secret injection to the deployment platform.

## Release and rollback discipline

1. Review the source changes and required tests before building.
2. Build from a known commit; retain the commit SHA and image digest.
3. Deploy to a non-production environment first.
4. Verify startup, authentication behavior, application logs, and the platform's external monitoring signals.
5. Promote only after the deployment checks pass.
6. For rollback, redeploy the previously recorded image digest and verify service behavior.

Do not treat a successful image build as proof that the service is healthy or production-ready.

## Current limitations

The repository's Dockerfile defines the image build and runtime entrypoint. This guide does not assume a Kubernetes manifest, Helm chart, Compose stack, automated release pipeline, or configured cluster health probe exists. Add platform-specific deployment resources only when they are implemented and verified.

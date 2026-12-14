# Runbooks

## API unavailable

1. Check the deployment and pod status in the target namespace.
2. Inspect recent container logs; preserve request IDs when correlating events.
3. Verify the configured image exists and can be pulled.
4. Check readiness/liveness probe failures and recent rollout events.
5. Confirm the service has the expected endpoints.
6. Roll back to the last known-good image only after identifying the failing rollout.

## Authentication failures

1. Confirm the caller is sending a bearer token.
2. Verify the `PLATFORM_AUTH_TOKEN` secret is present in the workload environment.
3. Check secret rotation history and caller configuration.
4. Never print or paste token values into logs, tickets, or chat.

## Elevated latency

1. Confirm the symptom with request latency and error data; metrics are not currently exported by this service.
2. Inspect application logs and dependency health.
3. Compare the current rollout with the last known-good version.
4. Avoid increasing timeouts as a substitute for finding the cause.

# Metrics

The API currently has no `/metrics` endpoint. This directory records the instrumentation contract; it is not a claim that metrics are already collected.

Proposed names (to be confirmed in code before dashboards or alert rules are added):

- `http_server_requests_total` — counter; method, route, and status class.
- `http_server_request_duration_seconds` — histogram; method and route.
- `http_server_in_flight_requests` — gauge.
- `policy_evaluations_total` — counter; outcome only.

Use bounded labels. Never label metrics with request IDs, actor IDs, raw paths, tokens, or resource identifiers.

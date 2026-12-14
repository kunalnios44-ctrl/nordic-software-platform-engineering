# Dashboards

No dashboard JSON is committed yet because the service does not currently expose a metrics endpoint. Adding panels now would create an attractive but non-functional operational view.

Create dashboards after instrumentation is implemented and its metric names, labels, and units are verified. Dashboards should cover service traffic, latency, errors, saturation, and policy decisions without exposing high-cardinality or sensitive labels.

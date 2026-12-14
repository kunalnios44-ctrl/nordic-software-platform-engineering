# Alert rules

Alert rules are intentionally not defined until the application exports verified metrics.

Before adding alerts, define an owner, severity, actionable response, and runbook link for each rule. Prefer symptom-based alerts (availability, error rate, and latency) over noisy resource-only thresholds. Never alert on labels containing user or request identifiers.

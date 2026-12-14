# Disaster recovery

## Current state

This repository does not yet provision a production database, backup schedule, or tested restore automation. Therefore no RPO or RTO is claimed.

## Recovery procedure

1. Declare the incident and identify the affected environment and data stores.
2. Stop unsafe writes if data integrity is in doubt.
3. Identify the latest verified backup and its integrity evidence.
4. Restore into an isolated environment using the documented database engine/version.
5. Apply migrations in order and validate schema compatibility.
6. Run application and data-integrity checks before routing traffic.
7. Record recovery timestamps, data loss (if any), and follow-up actions.

## Required operational work

Before production use, define backup frequency, retention, encryption, access controls, restore ownership, and measurable RPO/RTO. Perform and record restore drills; an untested backup is not a recovery guarantee.

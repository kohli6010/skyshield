# SkyShield - Solution Definition

## Overview
SkyShield is an automated flight insurance and disruption claims assessment platform.

## Architecture & Components
- **API (`cmd/api`)**: Entry point for the SkyShield service.
- **Claims (`internal/claims`)**: Ingestion, validation, and management of claim submissions.
- **Assessment (`internal/assessment`)**: Rule evaluation, eligibility checks, and decisioning engine.
- **Policies (`internal/policies`)**: Policy terms, coverage levels, limits, and payout rules.
- **Evidence (`internal/evidence`)**: Flight telemetry, meteorological records, and third-party verification data.
- **Agent (`internal/agent`)**: Autonomous AI agent handling claims reasoning, synthesis, and workflow orchestration.

## Data Store (`data/`)
- `data/claims/`: Sample and persisted claim submissions.
- `data/policies/`: Policy catalogs, conditions, and thresholds.
- `data/evidence/`: Collected reports, flight data, and weather evidence.

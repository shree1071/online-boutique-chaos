---
type: Incident
title: BoutiqueDeploymentUnavailable
description: BoutiqueDeploymentUnavailable
resource: boutique/currencyservice
tags:
    - fulcrum
    - incident
    - deployment
    - boutique
timestamp: "2026-12-27T18:58:17Z"
status: active
last_validated: "2026-12-27"
fingerprint: 096162bd4deb0d86a37af2d0f135c25144a47f36340778b4d6a587d7654efc26
confidence: 0.85
origin: fulcrum
---

## Decision

- **why keep:** BoutiqueDeploymentUnavailable
- **confidence:** 85%

## Symptom

BoutiqueDeploymentUnavailable

Affected resource: Deployment boutique/currencyservice

## Investigate

- what_changed: <untrusted_data source="tool:what_changed">
- pod_status: <untrusted_data source="tool:pod_status">
- query_logs: <untrusted_data source="tool:query_logs">
- query_metrics: <untrusted_data source="tool:query_metrics">

## Cause

1. **BoutiqueDeploymentUnavailable** (75%)

## Resolution

- Inspect boutique/currencyservice and apply a reversible fix after human approval (reversible=true)


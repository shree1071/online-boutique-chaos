---
type: Incident
title: Boutique currencyservice PodChaos container restarts
description: Boutique currencyservice PodChaos container restarts
resource: boutique/currencyservice
tags:
    - fulcrum
    - incident
    - deployment
    - boutique
timestamp: "2026-12-28T08:25:33Z"
status: active
last_validated: "2026-12-28"
fingerprint: fb09c412558cd51c9edc5bbdab6ec4f8d088c9fb7c0c36ac6c142489f7e6b7cc
confidence: 0.85
origin: fulcrum
---

## Decision

- **why keep:** Boutique currencyservice PodChaos container restarts
- **confidence:** 85%

## Symptom

Boutique currencyservice PodChaos container restarts

Affected resource: Deployment boutique/currencyservice-f7f6c554b-xqf56

## Investigate


## Cause

1. **Boutique currencyservice PodChaos container restarts** (80%)

## Resolution

- Fix currencyservice crash/restart loop and restore deployment readiness in boutique namespace (reversible=true)


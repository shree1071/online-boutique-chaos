---
type: Incident
title: BoutiqueStorefrontHTTP500 due to currencyservice PodChaos experiment
description: BoutiqueStorefrontHTTP500 due to currencyservice PodChaos experiment
resource: boutique/currencyservice
tags:
    - fulcrum
    - incident
    - deployment
    - boutique
timestamp: "2026-12-28T13:45:00Z"
status: active
last_validated: "2026-12-28"
fingerprint: 9a6b5ef5f998b8b86b945dcf6f66a17b39b4ee144d9915284ff84641c3cd86b5
confidence: 0.85
origin: fulcrum
---

## Decision

- **why keep:** BoutiqueStorefrontHTTP500 due to currencyservice PodChaos experiment
- **confidence:** 85%

## Symptom

BoutiqueStorefrontHTTP500 due to currencyservice PodChaos experiment

Affected resource: Deployment boutique/currencyservice

## Investigate


## Cause

1. **BoutiqueStorefrontHTTP500 due to currencyservice PodChaos experiment** (80%)

## Resolution

- Remove or disable the PodChaos experiment targeting currencyservice and ensure currencyservice deployment replica availability returns to normal. (reversible=true)


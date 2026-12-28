---
type: Incident
title: BoutiquePodRestarts
description: A Chaos Mesh PodChaos experiment (online-boutique-currency-pod-failure) injected a transient failure into the currencyservice pod, causing container restarts and readiness probe timeouts before recovering automatically.
resource: boutique/currencyservice
tags:
    - fulcrum
    - incident
    - deployment
    - boutique
timestamp: "2026-12-28T13:28:17Z"
status: active
last_validated: "2026-12-28"
fingerprint: 2ebe189586281d6da392074824a7586eb687c24818df0ddaee64c9379fa35455
confidence: 0.85
origin: fulcrum
---

## Decision

- **why keep:** A Chaos Mesh PodChaos experiment (online-boutique-currency-pod-failure) injected a transient failure into the currencyservice pod, causing container restarts and readiness probe timeouts before recovering automatically.
- **confidence:** 85%

## Symptom

BoutiquePodRestarts

Affected resource: Deployment boutique/currencyservice-77f7568fdd-sjqwp

## Investigate

- podchaos/online-boutique-currency-pod-failure target successfully applied and recovered for boutique/currencyservice-77f7568fdd-sjqwp

## Cause

1. **A Chaos Mesh PodChaos experiment (online-boutique-currency-pod-failure) injected a transient failure into the currencyservice pod, causing container restarts and readiness probe timeouts before recovering automatically.** (0%)

## Resolution

- Fix currency service stability issues by adjusting liveness and readiness probe timeouts and adding restart resilience in currencyservice deployment configuration. (reversible=false)


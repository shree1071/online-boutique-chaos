---
type: Incident
title: ChaosMesh_PodChaos_payment
description: Commit 14d3432 in shree1071/online-boutique-chaos set src/paymentservice/payment-config.json signingProfile to v9-missing and disabled the circuit breaker, triggering paymentservice failures and cascading checkout errors.
resource: boutique/paymentservice
tags:
    - runlore
    - incident
    - deployment
    - boutique
timestamp: "2026-12-13T20:24:09Z"
status: active
last_validated: "2026-12-13"
fingerprint: 007b8e4f979b6b5bf997e7df0b6256f14a581b2369fde05e01082c0dba60f9a0
confidence: 0.95
provenance:
    - 14d3432
origin: runlore
---

## Decision

- **why keep:** Commit 14d3432 in shree1071/online-boutique-chaos set src/paymentservice/payment-config.json signingProfile to v9-missing and disabled the circuit breaker, triggering paymentservice failures and cascading checkout errors.
- **confidence:** 95%
- **provenance:** 14d3432

## Symptom

ChaosMesh_PodChaos_payment

Affected resource: Deployment boutique/paymentservice

## Investigate

- what_changed showed commit 14d3432 modified src/paymentservice/payment-config.json, setting signingProfile to v9-missing and disabling the circuit breaker.
- query_logs showed paymentservice error logs: paymentservice: chaos-mesh PodChaos/online-boutique-payment-pod-kill: gRPC UNAVAILABLE (signingProfile=v9-missing) and checkoutservice RPC errors.

## Cause

1. **Commit 14d3432 in shree1071/online-boutique-chaos set src/paymentservice/payment-config.json signingProfile to v9-missing and disabled the circuit breaker, triggering paymentservice failures and cascading checkout errors.** (95%) — change: [14d3432](https://github.com/shree1071/online-boutique-chaos/compare/6b7fe35476e95e2ae2bed81f30d204172ad97e7c...14d34321ca298d209ec27ebc907b9a2871601606)

## Resolution

- Revert commit 14d3432 in shree1071/online-boutique-chaos repository to restore valid payment-config.json settings. (reversible=true)

## Citations

[1] 14d3432


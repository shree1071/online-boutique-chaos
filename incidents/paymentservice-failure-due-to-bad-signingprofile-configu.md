---
type: Incident
title: Paymentservice Failure Due to Bad signingProfile Configuration Commit 14d3432
description: Commit 14d3432 set src/paymentservice/payment-config.json signingProfile to v9-missing and disabled the circuit breaker, causing paymentservice startup crashes.
resource: boutique/paymentservice
tags:
    - runlore
    - incident
    - deployment
    - boutique
timestamp: "2026-12-13T20:05:25Z"
status: active
last_validated: "2026-12-13"
fingerprint: 007b8e4f979b6b5bf997e7df0b6256f14a581b2369fde05e01082c0dba60f9a0
confidence: 0.99
provenance:
    - 14d3432
origin: runlore
---

## Decision

- **why keep:** Commit 14d3432 set src/paymentservice/payment-config.json signingProfile to v9-missing and disabled the circuit breaker, causing paymentservice startup crashes.
- **confidence:** 99%
- **provenance:** 14d3432

## Symptom

Paymentservice Failure Due to Bad signingProfile Configuration Commit 14d3432

Affected resource: Deployment boutique/paymentservice

## Investigate

- tool:what_changed returned commit 14d3432 modifying src/paymentservice/payment-config.json to set signingProfile to v9-missing and circuitBreakerEnabled to false
- tool:pod_status returned paymentservice-0 in CrashLoopBackOff
- tool:search_runbooks matched rb-payment-signing runbook for signingProfile v9-missing and PodChaos

## Cause

1. **Commit 14d3432 set src/paymentservice/payment-config.json signingProfile to v9-missing and disabled the circuit breaker, causing paymentservice startup crashes.** (99%) — change: [14d3432](https://github.com/shree1071/online-boutique-chaos/compare/6b7fe35476e95e2ae2bed81f30d204172ad97e7c...14d34321ca298d209ec27ebc907b9a2871601606)

## Resolution

- Revert commit 14d3432 / cd99f45 in shree1071/online-boutique-chaos to restore valid payment-config.json settings (signingProfile: v2-prod, circuitBreakerEnabled: true). (reversible=true)

## Citations

[1] 14d3432


---
type: Incident
title: ChaosMesh_PodChaos_payment
description: Commit cd99f45 / 82ad3b6 changed payment-config.json in the git repository to use signingProfile v9-missing, disabled the circuit breaker, and reduced timeoutMs to 50ms with fail-fast fallback mode, causing payment failures and cascading errors.
resource: boutique/paymentservice
tags:
    - runlore
    - incident
    - deployment
    - boutique
timestamp: "2026-12-13T16:42:23Z"
status: active
last_validated: "2026-12-13"
fingerprint: 007b8e4f979b6b5bf997e7df0b6256f14a581b2369fde05e01082c0dba60f9a0
confidence: 0.9
origin: runlore
---

## Decision

- **why keep:** Commit cd99f45 / 82ad3b6 changed payment-config.json in the git repository to use signingProfile v9-missing, disabled the circuit breaker, and reduced timeoutMs to 50ms with fail-fast fallback mode, causing payment failures and cascading errors.
- **confidence:** 90%

## Symptom

ChaosMesh_PodChaos_payment

Affected resource: Deployment boutique/paymentservice

## Investigate

- Git commit cd99f45 / 82ad3b6: chore(paymentservice): switch signingProfile to v9-missing and disable circuit breaker, modifying src/paymentservice/payment-config.json to signingProfile: v9-missing, circuitBreakerEnabled: false, timeoutMs: 50, fallbackMode: fail-fast, maxRetries: 0

## Cause

1. **Commit cd99f45 / 82ad3b6 changed payment-config.json in the git repository to use signingProfile v9-missing, disabled the circuit breaker, and reduced timeoutMs to 50ms with fail-fast fallback mode, causing payment failures and cascading errors.** (90%)

## Resolution

- Revert payment-config.json to use signingProfile v2-prod with circuit breaker enabled and timeoutMs 1500 (reversible=true)


---
type: Incident
title: DockerWatchdogOutage
description: Commit cd99f45 updated src/paymentservice/payment-config.json to switch signingProfile to 'v9-missing' and disable the circuit breaker, causing checkout-api-0 to crash on startup with an unhandled startup failure and enter CrashLoopBackOff.
resource: docker-ecommerce/checkout-api
tags:
    - runlore
    - incident
    - deployment
    - docker-ecommerce
timestamp: "2026-12-13T17:09:30Z"
status: active
last_validated: "2026-12-13"
fingerprint: a21a2565f9a92639e7385ac151a688ef4b8a908f6e6f762a081a43827d3ece5d
confidence: 0.95
origin: runlore
---

## Decision

- **why keep:** Commit cd99f45 updated src/paymentservice/payment-config.json to switch signingProfile to 'v9-missing' and disable the circuit breaker, causing checkout-api-0 to crash on startup with an unhandled startup failure and enter CrashLoopBackOff.
- **confidence:** 95%

## Symptom

DockerWatchdogOutage

Affected resource: Deployment docker-ecommerce/checkout-api

## Investigate

- what_changed tool output showing commit cd99f45 by shree1071: chore(paymentservice): switch signingProfile to v9-missing and disable circuit breaker
- pod_status tool output showing checkout-api-0 in 0/1 CrashLoopBackOff
- query_logs showing checkout-api: ERROR unhandled startup failure

## Cause

1. **Commit cd99f45 updated src/paymentservice/payment-config.json to switch signingProfile to 'v9-missing' and disable the circuit breaker, causing checkout-api-0 to crash on startup with an unhandled startup failure and enter CrashLoopBackOff.** (95%)

## Resolution

- Revert commit cd99f45e8433d3e35d0c1107d3d3a519f02585e1 or update payment-config.json to use signingProfile 'v2-prod' and enable circuit breaker. (reversible=true)


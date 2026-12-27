---
type: Incident
title: DockerWatchdogOutage
description: The checkout-api container is timing out and failing health checks due to unreachable Redis dependency and incorrect payment service configuration changes (signingProfile v9-missing).
resource: docker-ecommerce/checkout-api
tags:
    - fulcrum
    - incident
    - deployment
    - docker-ecommerce
timestamp: "2026-12-27T18:46:51Z"
status: active
last_validated: "2026-12-27"
fingerprint: a21a2565f9a92639e7385ac151a688ef4b8a908f6e6f762a081a43827d3ece5d
confidence: 0.85
origin: fulcrum
---

## Decision

- **why keep:** The checkout-api container is timing out and failing health checks due to unreachable Redis dependency and incorrect payment service configuration changes (signingProfile v9-missing).
- **confidence:** 85%

## Symptom

DockerWatchdogOutage

Affected resource: Deployment docker-ecommerce/checkout-api

## Investigate

- Tool `what_changed` showed recent commits in shree1071/online-boutique-chaos modifying `src/paymentservice/payment-config.json` with signingProfile set to v9-missing and circuitBreakerEnabled to false
- Tool `query_logs` for `fulcrum-checkout-api` showed errors: `Redis dependency unreachable at redis:6379 ETIMEDOUT connecting to redis://redis:6379`

## Cause

1. **The checkout-api container is timing out and failing health checks due to unreachable Redis dependency and incorrect payment service configuration changes (signingProfile v9-missing).** (0%)

## Resolution

- Fix checkout-api Redis connection timeout issue by updating connection configuration or retry parameters. (reversible=false)


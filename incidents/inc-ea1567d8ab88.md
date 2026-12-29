---
type: Incident
title: Storefront cart lookup failed
description: The active cartservice PodChaos experiment likely caused the homepage cart lookup to fail.
resource: boutique-cart-demo/cartservice
tags:
    - fulcrum
    - incident
    - deployment
    - boutique-cart-demo
timestamp: "2026-12-29T01:42:56Z"
status: active
last_validated: "2026-12-29"
fingerprint: c616b62ab695bc3a3c98f7ba4f9f949b518ebe24ed3fc232e62ef5f3bf675290
provenance:
    - podchaos/fulcrum-cart-pod-failure
origin: fulcrum
---

## Decision

- **why keep:** The active cartservice PodChaos experiment likely caused the homepage cart lookup to fail.
- **confidence:** 0%
- **provenance:** podchaos/fulcrum-cart-pod-failure

## Symptom

Storefront cart lookup failed

Affected resource: Deployment boutique-cart-demo/cartservice

## Investigate

- podchaos/fulcrum-cart-pod-failure pod-failure AllInjected=True boutique-cart-demo/cartservice-86949dc745-vmv26 Apply succeeded 2026-12-29T01:42:53Z
- frontend ready 1/1, cartservice ready 0/1
- GET / HTTP 500 could not retrieve cart
- 2026-12-29T01:42:55.227115667Z could not retrieve cart (gRPC Unavailable)

## Cause

1. **The active cartservice PodChaos experiment likely caused the homepage cart lookup to fail.** (0%) — change: podchaos/fulcrum-cart-pod-failure

## Resolution

- Run demo-cart recover. Verify the catalogue on 8084 and the restored cart count. Review the homepage fallback separately. (reversible=true)

## Citations

[1] podchaos/fulcrum-cart-pod-failure


# Online Boutique (`microservices-demo`) + Chaos Mesh Fault Suite

This repository pairs Google Cloud Platform's [Online Boutique (`microservices-demo`)](https://github.com/GoogleCloudPlatform/microservices-demo) 11-microservice e-commerce stack with reproducible [Chaos Mesh (`chaos-mesh/chaos-mesh`)](https://github.com/chaos-mesh/chaos-mesh) `chaos-mesh.org/v1alpha1` chaos experiments for **Fulcrum AI SRE** root-cause analysis and human-gated GitHub PR remediation.

## Included Chaos Mesh Experiments (`chaos-mesh/experiments/`)

| File | CRD Kind | Target Workload | Fault Injected |
| --- | --- | --- | --- |
| `01-payment-pod-kill.yaml` | `PodChaos` | `paymentservice` | Immediate pod termination (`gracePeriod: 0`) triggering checkout failures |
| `02-checkout-payment-network-delay.yaml` | `NetworkChaos` | `checkoutservice` → `paymentservice` | `450ms ± 50ms` latency injection across payment gRPC calls |
| `03-shipping-network-partition.yaml` | `NetworkChaos` | `shippingservice` ↔ `checkoutservice` | Symmetric network partition blocking shipping quotes |
| `04-redis-cart-cpu-stress.yaml` | `StressChaos` | `redis-cart` | 2 CPU workers at 95% load + 128MB memory pressure |
| `05-frontend-http-abort.yaml` | `HTTPChaos` | `frontend` (`POST /cart/checkout`) | HTTP request abort causing customer checkout 503s |
| `06-currency-dns-chaos.yaml` | `DNSChaos` | `checkoutservice` → `currencyservice*` | DNS resolution failure for currency conversions |

## Quickstart

```powershell
# 1. Deploy Online Boutique + Chaos Mesh
.\chaos-mesh\install.ps1

# 2. Inject a reproducible Chaos Mesh fault
.\chaos-mesh\inject.ps1 -Experiment network-delay

# 3. Clean up all Chaos Mesh faults (human-approved recovery)
.\chaos-mesh\inject.ps1 -Experiment recover
```

$ErrorActionPreference = "Stop"

Write-Host "==> 1. Creating namespaces (boutique, chaos-mesh)"
kubectl create namespace boutique --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace chaos-mesh --dry-run=client -o yaml | kubectl apply -f -

Write-Host "==> 2. Installing Google Cloud Online Boutique (microservices-demo) into namespace 'boutique'"
kubectl apply -n boutique -f (Join-Path $PSScriptRoot "..\release\kubernetes-manifests.yaml")

Write-Host "==> 3. Installing Chaos Mesh (https://github.com/chaos-mesh/chaos-mesh) via Helm"
if (Get-Command helm -ErrorAction SilentlyContinue) {
    helm repo add chaos-mesh https://charts.chaos-mesh.org 2>$null
    helm repo update
    helm upgrade --install chaos-mesh chaos-mesh/chaos-mesh -n chaos-mesh --set chaosDaemon.runtime=containerd --set chaosDaemon.socketPath=/run/containerd/containerd.sock --version 2.7.0
} else {
    Write-Warning "Helm not installed locally; install Chaos Mesh via: curl -sSL https://mirrors.chaos-mesh.org/v2.7.0/install.sh | bash"
}

Write-Host "==> Done! Verify pods:"
kubectl get pods -n boutique
kubectl get pods -n chaos-mesh

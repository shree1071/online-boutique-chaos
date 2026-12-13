param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("pod-kill","network-delay","partition","cpu-stress","http-abort","dns-fail","recover")]
    [string]$Experiment
)

$ErrorActionPreference = "Stop"
$expDir = Join-Path $PSScriptRoot "experiments"

if ($Experiment -eq "recover") {
    Write-Host "==> Deleting all active Chaos Mesh experiments in namespace 'boutique'..."
    kubectl delete -n boutique -f $expDir --ignore-not-found
    Write-Host "==> Recovered."
    exit 0
}

$map = @{
    "pod-kill"      = "01-payment-pod-kill.yaml"
    "network-delay" = "02-checkout-payment-network-delay.yaml"
    "partition"     = "03-shipping-network-partition.yaml"
    "cpu-stress"    = "04-redis-cart-cpu-stress.yaml"
    "http-abort"    = "05-frontend-http-abort.yaml"
    "dns-fail"      = "06-currency-dns-chaos.yaml"
}

$file = Join-Path $expDir $map[$Experiment]
Write-Host "==> Applying Chaos Mesh experiment: $file"
kubectl apply -f $file
kubectl get podchaos,networkchaos,stresschaos,httpchaos,dnschaos -n boutique 2>$null

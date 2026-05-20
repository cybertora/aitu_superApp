# Kubernetes manifests

Minimal production-grade manifests for AITU SuperApp.

## Topology

```
aitu (namespace)
├── ingress (nginx + cert-manager)
│   ├── app.aitu.example  → frontend:3000
│   └── api.aitu.example  → gateway:8080
├── frontend (Deployment, 2 replicas)
├── gateway  (Deployment, 2 replicas + HPA 2–6, CPU 70%)
├── education / admin / community (Deployments, 2 replicas each, gRPC)
├── postgres-{edu, admin, community} (StatefulSets, PVC 10Gi each)
├── redis-{edu, admin, community} (Deployments, 256Mi LRU)
└── nats (StatefulSet, JetStream on PVC 5Gi)
```

## Apply

```bash
# 1. Edit secret.example.yaml — set real passwords (or use SealedSecrets)
kubectl apply -k k8s/base

# 2. Watch
kubectl -n aitu get pods -w
```

## Notes

- Images are pulled from `ghcr.io/aitu-superapp/*:latest` — CI must push them
  (see `.github/workflows/docker.yml`).
- Observability (Prometheus / Grafana / Tempo / Loki) is deployed separately —
  recommended via `kube-prometheus-stack` Helm chart with scrape annotations
  picked up from `prometheus.io/scrape: "true"` on pods.
- Persistent volumes use the cluster's default StorageClass — override via
  `volumeClaimTemplates[].spec.storageClassName` if needed.
- For production: replace `secret.example.yaml` with SealedSecrets, set
  `imagePullPolicy: Always` only for canary tag, and tune HPA targets.

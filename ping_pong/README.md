# Exercise 4.4: Canary Deployment with Prometheus Analysis

This exercise implements a canary deployment for the Ping-pong application using Argo Rollouts and Prometheus metrics.

## Components

1. **AnalysisTemplate** (`manifests/analysistemplate.yaml`):
   - Queries Prometheus for the CPU usage rate of all containers in the `exercises` namespace over a 5-minute window:
     ```promql
     scalar(sum(rate(container_cpu_usage_seconds_total{namespace="exercises"}[5m])))
     ```
   - Checks the condition `result < 0.2`.
   - If the CPU rate exceeds the threshold, the metric check fails and triggers an automated rollback.

2. **Rollout** (`manifests/rollout.yaml`):
   - Configures a canary release strategy with:
     - 50% traffic weight to canary pods
     - 15-second pause
     - Step-based analysis using the `cpu-usage-rate` template
     - Automatic promotion to 100% upon successful metric evaluations

## Verification

- **Failure & Automatic Rollback**: When tested with an artificially low threshold (`result < 0.00001`), Argo Rollouts failed the `AnalysisRun` and automatically aborted the rollout, scaling down the canary replica set and rolling back to stable revision 1.
- **Success & Promotion**: With the proper threshold (`result < 0.2`), the 3 evaluations succeeded (`✔ Successful`), and the rollout automatically promoted revision 2 to 100% stable (`✔ Healthy`).

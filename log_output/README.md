# Log Output Application

## Exercise 4.7: Baby steps to GitOps

The Log Output application is deployed and managed via GitOps using **ArgoCD**.

### Workflow:
1. Manifests are defined with Kustomize in [`kustomization.yaml`](kustomization.yaml).
2. GitHub Actions workflow [`.github/workflows/log-output.yaml`](../.github/workflows/log-output.yaml) builds and pushes the image tagged with `$GITHUB_SHA` upon changes to `log_output/**`.
3. The workflow uses `kustomize edit set image` to update `kustomization.yaml` and commits the new revision to GitHub.
4. ArgoCD detects the change and automatically synchronizes the cluster state.

### ArgoCD Application:
![ArgoCD Application](argocd-log-output.png)

---

## Exercise 5.3: Log App, the Service Mesh Edition

Extended the Log Output application to call a new FastAPI `greeter` service (`../greeter/`) over Istio Ambient Mode, with L7 traffic splitting via a Waypoint Proxy and Gateway API `HTTPRoute`:

- **`greeter-svc`** (`ClusterIP`): Parent service called by `log-output` (`GREETER_URL=http://greeter-svc:80`).
- **`greeter-route`** (`HTTPRoute` with `parentRefs` targeting `greeter-svc`): Splits traffic **75%** to `greeter-svc-v1` (`Hello from version 1`) and **25%** to `greeter-svc-v2` (`Hello from version 2`).

### Kiali Traffic Graph
![Kiali Greeter Traffic Split](kiali-greeter-split.png)

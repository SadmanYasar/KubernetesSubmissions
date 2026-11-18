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

# The Project

## Exercise 3.9: DBaaS vs DIY (Database Comparison)

A comprehensive architectural comparison between using a **Database-as-a-Service (DBaaS)** such as **Google Cloud SQL for PostgreSQL** versus running a **Do-It-Yourself (DIY)** PostgreSQL deployment on **Google Kubernetes Engine (GKE)** using `StatefulSets` and `PersistentVolumeClaims (PVC)`.

---

### Comparison Matrix

| Dimension | Managed DBaaS (Google Cloud SQL) | DIY on Kubernetes (GKE StatefulSet + PVC) |
| :--- | :--- | :--- |
| **Initial Setup & Complexity** | **Low:** Single command (`gcloud sql instances create`) or web console form. GCP sets up OS, storage, networking, database engine, and connection pooling proxies automatically. | **Moderate to High:** Requires writing YAML manifests (`StatefulSet`, `Service`, `PersistentVolumeClaim`, `ConfigMap`, `Secret`). Requires proper storage classes (`standard-rwo`), volume claim templates, and `PodDisruptionBudgets`. |
| **Direct Infrastructure Costs** | **Higher direct bill:** Carries a managed service premium ("convenience tax"). A basic custom instance (`db-custom-1-3840`) costs ~$35–$45/month, and enabling High Availability (HA) doubles compute costs. | **Lower direct infrastructure bill:** Database consumes raw compute and storage from existing GKE worker nodes without managed service surcharge. Persistent disk costs only ~$0.04–$0.08/GB/month. |
| **Human & Operational Costs** | **Low:** Routine maintenance, minor/major version upgrades, security patches, and hardware failures are fully automated by Google Cloud. | **High:** Requires dedicated SRE / DBA engineering time. The team is fully responsible for security updates, schema migrations, engine upgrades, volume resizing, and troubleshooting split-brain or node crashes. |
| **Backup & Point-in-Time Recovery (PITR)** | **Built-in & Automated:** Automated daily backups with configurable retention (1–365 days) and transaction logging for PITR down to the exact second. Restoration requires a single click or CLI call (`gcloud sql backups restore`). | **DIY / Complex:** Native Kubernetes PVC snapshots or cron jobs (`pg_dump`) must be custom-built and stored off-cluster (e.g., GCS buckets). Implementing PITR requires deploying advanced operators (such as **CloudNativePG** or **Crunchy Data PGO**) and managing Write-Ahead Logs (WAL) archiving. |
| **High Availability & Failover** | **Turnkey SLA:** Multi-zone replication with automated health checks and failover (typically < 60 seconds) backed by a 99.95% or 99.99% Cloud SQL SLA. | **Manual / Operator-Dependent:** Plain `StatefulSets` provide pod restart on failure, but **not automatic database replication or failover**. If a node dies, the pod must detach and remount the PVC on a new node (causing downtime). True HA requires multi-pod consensus (Patroni / Raft / CloudNativePG). |
| **Scalability** | **Vertical:** Sliders to adjust vCPUs and RAM with minimal downtime; automated storage auto-increase. Read replicas can be spun up across regions. | **Configurable:** Pod CPU/memory requests/limits can be edited; storage expanded via PVC resize (`allowVolumeExpansion: true`). Read replicas require manual configuration or database operators. |
| **Control & Customization** | **Restricted:** Limited root access, locked-down file system, restricted configuration flags, and only approved PostgreSQL extensions allowed. | **Complete:** Full root access to container, ability to run arbitrary extensions (e.g., pgvector, PostGIS, custom plugins), custom kernel parameters, and fine-tuned `postgresql.conf` options. |
| **Workload Decoupling** | **Independent:** Database lifecycle is isolated from cluster upgrades, node pool recreations, or GKE maintenance windows. | **Coupled:** Database shares node resources with applications. Cluster-level maintenance, upgrades, or node evictions directly impact database availability. |

---

### Detailed Analysis

#### 1. Setup & Initialization Effort
* **Cloud SQL (DBaaS)**:
  - Can be provisioned with standard IaC tools (Terraform, Pulumi) or `gcloud`:
    ```bash
    gcloud sql instances create my-db --database-version=POSTGRES_16 --tier=db-custom-1-3840 --region=asia-south1
    ```
  - Connection from GKE is securely established via the **Cloud SQL Auth Proxy** (either as a sidecar or Operator) using IAM authentication without exposing public IP addresses.
* **DIY GKE (StatefulSet)**:
  - Needs a `StatefulSet` with stable network identity (`postgres-0`), headless service (`postgres-svc`), and `volumeClaimTemplates` mounting a GKE persistent disk.
  - While simple for local development or single-replica homework projects, productionizing requires an Operator (like CloudNativePG) to handle initialization scripts, secrets, and replication topologies.

#### 2. Cost Breakdown (Direct vs. Total Cost of Ownership)
* **Direct Cost**:
  - GKE DIY appears cheaper on raw invoices because a small database pod can coexist with other services on an existing `e2-small` or `e2-medium` node.
  - Cloud SQL charges an hourly rate for dedicated database compute, storage, and automated backups.
* **Total Cost of Ownership (TCO)**:
  - When factoring in engineering hours spent configuring backups, monitoring disk capacity, performing failover drills, and upgrading major PostgreSQL versions, Cloud SQL often proves significantly more cost-effective for small-to-medium teams.

#### 3. Backups and Disaster Recovery
* **Cloud SQL**:
  - Automatically captures disk snapshots and archives write-ahead logs (WAL).
  - Point-in-Time Recovery allows rolling back to any specific second within the retention window.
* **DIY GKE**:
  - Backups require scheduling a Kubernetes `CronJob` running `pg_dump` and uploading tarballs to Google Cloud Storage (GCS).
  - Restoring from volume snapshots requires understanding CSI volume snapshot classes and Kubernetes snapshot controllers.

---

### Summary & Recommendations

* **Choose Google Cloud SQL (DBaaS) when**:
  - Running production applications where high availability, automated point-in-time recovery, and 24/7 reliability are non-negotiable.
  - The team consists primarily of developers without dedicated DBA/SRE support.
  - Data safety and maintenance velocity take priority over minimal cloud compute spend.

* **Choose DIY on GKE (StatefulSet + PVC) when**:
  - Running development, test, staging, or ephemeral branch environments (like the dynamic branch environments in Exercise 3.7).
  - Running at a massive scale where DBaaS markups become economically prohibitive.
  - The application requires specialized database extensions, custom binaries, or multi-cloud / on-premise portability that managed cloud offerings do not support.

---

## Exercise 3.10: Database Backups to Google Cloud Storage

Screenshot of Google Cloud Storage bucket containing the database backup generated by the backup CronJob:

![Google Cloud Storage Bucket Backup](image.png)

---

## Exercise 3.12: GKE Application Logs

Screenshot of Google Cloud Logs Explorer displaying the application log when a new todo is created in the backend service:

![GKE Application Logs when a new todo is created](logs.png)

---

## Exercise 4.3: Prometheus Query

### Commands Used:
1. Start Prometheus with Helm:
   ```bash
   helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
   helm repo update
   helm install prom prometheus-community/prometheus -n prometheus --create-namespace
   ```
2. Port-forward to access the Prometheus GUI on port 9090:
   ```bash
   kubectl port-forward svc/prom-prometheus-server -n prometheus 9090:80
   ```
3. Query executed in the Prometheus UI to show the number of pods created by StatefulSets:
   ```promql
   count(kube_pod_info{created_by_kind="StatefulSet"})
   ```
   *(or equivalently: `sum(kube_pod_info{created_by_kind="StatefulSet"})`)*

### Query Result Screenshot:
![Prometheus Query Result](prometheus-query.png)

---

## Exercise 4.6: NATS Messaging & Rust Broadcaster

### Architecture
- **NATS Server**: Installed in namespace `nats` via official Helm chart (`nats/nats`). Available internally at `nats://my-nats.nats.svc.cluster.local:4222`.
- **Todo Backend (Go)**: Publishes JSON events to NATS subject `todos` on creation (`POST /todos`) and completion (`PUT /todos/<id>`).
- **Broadcaster (Rust)**: Built using `async-nats`, `tokio`, `reqwest`, and `serde`. Subscribes to subject `todos` using queue group `broadcaster-group` and forwards notifications via HTTP POST to Slack.
- **Queue Group Load Balancing**: Scaled to **6 replicas** (`replicas: 6`). Because NATS queue groups distribute messages to exactly one subscriber in the group, each todo event is delivered and posted to Slack exactly once without duplicates.

### Slack Notifications
![Slack Todo Notifications](slack-notification.png)

---

## Exercise 4.8: The Project, Step 24 (GitOps with ArgoCD)

The application has been transitioned from push-based continuous deployment (`kubectl apply` from CI) to pull-based GitOps managed by **ArgoCD**.

### Architecture:
1. **Source of Truth**: All Kubernetes manifests for the application are organized with Kustomize under [`the_project/`](.) and [`the_project/manifests/`](manifests/).
2. **CI Pipeline**: [`.github/workflows/main.yaml`](../.github/workflows/main.yaml) triggers on code changes to `the_project/**`. It authenticates with Google Cloud via Workload Identity Federation, builds the frontend container, pushes it to Google Artifact Registry (`asia-south1-docker.pkg.dev`), and executes `kustomize edit set image` to update `the_project/kustomization.yaml` with the release SHA tag before committing back to `main`.
3. **CD Reconciliation Loop**: ArgoCD runs inside the GKE cluster and tracks the `the_project` directory on the `main` branch. When a new commit lands, ArgoCD detects the change, compares desired state in Git against live cluster state, and automatically synchronizes the rollout in the `project` namespace without any external cluster access needed.

---

## Exercise 4.9: The Project, Step 25 (Multi-Environment GitOps)

The application setup is extended to support two isolated environments: **staging** and **production**, configured entirely via Kustomize overlays and declarative ArgoCD applications.

### 1. Environment Isolation & Namespaces
- **Staging** runs in namespace `staging`.
- **Production** runs in namespace `production`.
- Declarative ArgoCD Applications are defined in [`argocd/applications.yaml`](https://github.com/SadmanYasar/the-project-gitops-config/blob/main/argocd/applications.yaml) in the configuration repository:
  - `the-project-staging`: Targets path `the_project/overlays/staging` in namespace `staging`.
  - `the-project-production`: Targets path `the_project/overlays/prod` in namespace `production`.

### 2. Kustomize Architecture
- **`base/`**: Contains shared infrastructure definitions (Go Frontend, Todo Backend, PostgreSQL StatefulSet & Service, NATS configuration, persistent volume claims, ConfigMaps, and random todo CronJob).
- **`overlays/staging/`**:
  - Sets `namespace: staging`.
  - **Logging-Only Broadcaster**: Patches `broadcaster-dep` with `FORWARD_ENABLED: "false"` so incoming NATS events are logged to stdout without forwarding to external webhooks (Slack).
  - **No Database Backup**: Excludes the GCS database backup CronJob.
- **`overlays/prod/`**:
  - Sets `namespace: production`.
  - **Active Forwarding Broadcaster**: Uses production secrets (`broadcaster-secret`) to forward events to Slack.
  - **Active Database Backups**: Includes `backup-serviceaccount.yaml` and `backup-cronjob.yaml` to upload daily SQL dumps to Google Cloud Storage.

### 3. Automated CI/CD Pipelines
- **Push to `main`** (`.github/workflows/the-project-staging.yaml`):
  - Builds and publishes image `the-project:staging-$GITHUB_SHA`.
  - Updates `the_project/overlays/staging/kustomization.yaml`.
  - Commits to `main` -> ArgoCD automatically synchronizes `staging`.
- **Push to Git Tag** (`.github/workflows/the-project-production.yaml`):
  - Builds and publishes image `the-project:$TAG`.
  - Updates `the_project/overlays/prod/kustomization.yaml`.
  - Commits to `main` -> ArgoCD automatically synchronizes `production`.

---

## Exercise 4.10: The Project, the Grande Finale (Decoupled Repositories)

The setup has been finalized to use **two completely separate repositories** for the application code and the cluster configurations, achieving true production-grade GitOps separation of concerns.

### 1. Repository Decoupling
- **Application Code Repository**: [`SadmanYasar/KubernetesSubmissions`](https://github.com/SadmanYasar/KubernetesSubmissions)
  - Contains all application source code (Go backend, Rust broadcaster, frontend, tests), Dockerfiles, and application CI workflows.
- **Configuration & Infrastructure Repository**: [**`SadmanYasar/the-project-gitops-config`**](https://github.com/SadmanYasar/the-project-gitops-config) (Private)
  - Single source of truth for both **Terraform cloud infrastructure** (`terraform/`) and **Kubernetes configurations** (`base/`, `overlays/staging/`, `overlays/prod/`, `argocd/`, `monitoring/`).
  - Completely decoupled from application code commits and developers' direct push access.

### 2. Infrastructure as Code (Terraform CI/CD)
- **Remote State**: Stored in Google Cloud Storage (`gs://dwk-tfstate-513220`) with object versioning enabled so state is shared across team members and CI.
- **Automated Pipeline** (`the-project-gitops-config/.github/workflows/terraform.yaml`):
  - **Pull Requests** touching `terraform/**`: Automatically runs `terraform fmt -check`, `terraform validate`, and `terraform plan`, posting the diff as a PR comment for review.
  - **Merge to `main`**: Automatically runs `terraform apply -auto-approve` using GCP Workload Identity Federation.
  - **Cluster Scaling**: Node pool scaling (`enable_autoscaling`, `node_count`, `min_node_count`, `max_node_count`) is parameterized in `variables.tf` so starting/stopping the cluster is handled declaratively via PRs.

### 2. Cross-Repository CI/CD Pipeline
- **Authentication**: A secure SSH Deploy Key (`CONFIG_REPO_DEPLOY_KEY`) allows the GitHub Actions workflows in `KubernetesSubmissions` to clone, edit, and push updated image tags to the private `the-project-gitops-config` repository.
- **Staging Rollout** ([`.github/workflows/the-project-staging.yaml`](../.github/workflows/the-project-staging.yaml)):
  - Push to `main` in the code repo triggers building `the-project:staging-$GITHUB_SHA` and `broadcaster:2.0`.
  - Checks out `SadmanYasar/the-project-gitops-config`, runs `kustomize edit set image`, and commits directly to the config repo.
  - Zero self-committing loop issues on the code repo.
- **Production Rollout** ([`.github/workflows/the-project-production.yaml`](../.github/workflows/the-project-production.yaml)):
  - Push of a git release tag (e.g. `4.10`) triggers building `the-project:$TAG`.
  - Checks out `SadmanYasar/the-project-gitops-config`, runs `kustomize edit set image`, and commits to the config repo.

### 3. ArgoCD Deployment
- ArgoCD monitors **only** the private configuration repository:
  - `the-project-staging`: Watches `git@github.com:SadmanYasar/the-project-gitops-config.git` path `overlays/staging`.
  - `the-project-production`: Watches `git@github.com:SadmanYasar/the-project-gitops-config.git` path `overlays/prod`.
- Access is authenticated via an ArgoCD Kubernetes Secret with label `argocd.argoproj.io/secret-type: repository`.

---

## Exercise 5.2: Getting Started with Istio Service Mesh (Ambient Mode)

Istio was installed in **Ambient Mode** on a local `k3d` cluster (`v1.33.1-k3s1`, Traefik disabled) with Kubernetes Gateway API CRDs, Prometheus (`monitoring` namespace), Grafana, and Kiali.

### Commands Used
1. **Create `k3d` cluster & install Istio Ambient Mode:**
   ```bash
   k3d cluster create istio-cluster \
     --image rancher/k3s:v1.33.1-k3s1 \
     --api-port 6550 \
     -p '9080:80@loadbalancer' \
     -p '9443:443@loadbalancer' \
     --agents 2 \
     --k3s-arg '--disable=traefik@server:*'

   istioctl install --set profile=ambient --set values.global.platform=k3d --skip-confirmation
   ```
2. **Deploy Bookinfo, Gateway API, and enable Ambient Mode:**
   ```bash
   kubectl apply -f samples/bookinfo/platform/kube/bookinfo.yaml
   kubectl apply -f samples/bookinfo/platform/kube/bookinfo-versions.yaml
   kubectl apply -f samples/bookinfo/gateway-api/bookinfo-gateway.yaml
   kubectl label namespace default istio.io/dataplane-mode=ambient
   ```
3. **Install Prometheus, Kiali (configured with `http://prom-prometheus-server.monitoring:80`), and Grafana:**
   ```bash
   helm install prom prometheus-community/prometheus -n monitoring --create-namespace
   kubectl apply -f samples/addons/kiali.yaml
   kubectl apply -f samples/addons/grafana.yaml
   ```

### Kiali Overview (Ambient Mode)
![Kiali Ambient Mode Overview](kiali-ambient.png)

---

## Exercise 5.8: CNCF Landscape

![CNCF Landscape](cncf-landscape.jpg)

**Directly Used (Red):**
* **Kubernetes:** Container orchestration across all parts.
* **Helm:** Installed Prometheus, Grafana, Loki, and NATS.
* **Argo (ArgoCD & Argo Rollouts):** GitOps delivery and canary rollouts in Part 4.
* **Flux:** GitOps continuous delivery.
* **GitHub Actions:** Automated CI/CD builds and GitOps commits.
* **NATS:** Messaging between Todo Backend and Broadcaster in Part 4.
* **Knative:** Serverless Serving (`hello` and `ping-pong`) in Part 5.
* **Istio & Kiali:** Ambient service mesh and traffic visualization in Part 5.
* **Prometheus:** Cluster and mesh metrics in Parts 4–5.

**Indirectly Used (Blue):**
* **etcd:** Kubernetes' underlying key-value state store.
* **containerd:** Container runtime used by K3s and GKE.








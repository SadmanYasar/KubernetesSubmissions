# Infrastructure as Code with Terraform

This directory manages the cloud infrastructure on Google Cloud Platform (GCP) for the Kubernetes course exercises.

## Managed Resources

- **GKE Cluster (`dwk-cluster`)**: Zonal Kubernetes cluster in `<ZONE>` with Workload Identity enabled.
- **Node Pool (`default-pool`)**: Configured with `e2-small` instances and 32 GB balanced persistent disks to stay safely within regional SSD disk quotas.
- **Artifact Registry (`my-artifact`)**: Docker image repository at `<REGION>-docker.pkg.dev/<PROJECT_ID>/my-artifact`.
- **Cloud Storage Bucket**: Secure storage for daily automated PostgreSQL backups.
- **Workload Identity & IAM**: Binds GCP Service Account to Kubernetes Service Account `project/backup-sa`.

## Quick Start

### 1. Configure Variables
Copy the example variables file and fill in your GCP project values:
```bash
cp terraform.tfvars.example terraform.tfvars
```

### 2. Initialize Terraform
```bash
cd terraform
terraform init
```

### 3. Check the Plan
```bash
terraform plan
```

### 4. Scaling Nodes (Save Costs)
To scale the cluster up to 4 nodes when working, edit your local `terraform.tfvars`:
```hcl
node_count = 4
```
Then run:
```bash
terraform apply
```

To pause compute billing (scale to 0 nodes), set `node_count = 0` in `terraform.tfvars` and run `terraform apply`.

### 5. Importing Existing Resources (Optional)
If you wish to adopt existing live GCP resources into Terraform state without recreation:
```bash
terraform import google_artifact_registry_repository.docker_repo projects/<PROJECT_ID>/locations/<REGION>/repositories/<REPOSITORY_ID>
terraform import google_storage_bucket.backup_bucket <BACKUP_BUCKET_NAME>
terraform import google_service_account.storage_sa projects/<PROJECT_ID>/serviceAccounts/<SA_NAME>@<PROJECT_ID>.iam.gserviceaccount.com
terraform import google_container_cluster.primary projects/<PROJECT_ID>/locations/<ZONE>/clusters/<CLUSTER_NAME>
terraform import google_container_node_pool.default_pool projects/<PROJECT_ID>/locations/<ZONE>/clusters/<CLUSTER_NAME>/nodePools/<NODE_POOL_NAME>
```

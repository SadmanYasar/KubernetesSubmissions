output "cluster_name" {
  description = "GKE Cluster Name"
  value       = google_container_cluster.primary.name
}

output "cluster_endpoint" {
  description = "GKE Cluster Control Plane Host"
  value       = google_container_cluster.primary.endpoint
}

output "backup_bucket_url" {
  description = "GCS Storage Bucket URL for database backups"
  value       = google_storage_bucket.backup_bucket.url
}

output "artifact_registry_repo" {
  description = "Docker repository path in Artifact Registry"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.docker_repo.repository_id}"
}

output "storage_service_account_email" {
  description = "Email of the GCP Service Account bound to GKE Workload Identity"
  value       = google_service_account.storage_sa.email
}

# Artifact Registry repository for application images
resource "google_artifact_registry_repository" "docker_repo" {
  location      = var.region
  repository_id = var.artifact_repository_id
  format        = "DOCKER"
  description   = "Docker repository for DevOps with Kubernetes"
}

# GCS Bucket for daily Todo database backups
resource "google_storage_bucket" "backup_bucket" {
  name                        = var.backup_bucket_name
  location                    = var.region
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  force_destroy               = false
}

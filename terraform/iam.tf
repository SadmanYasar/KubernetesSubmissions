# Google Service Account used by GKE Pods to upload backups to GCS
resource "google_service_account" "storage_sa" {
  account_id   = "my-storage-sa"
  display_name = "Pod Storage SA"
}

# Grant Storage Object Admin role on the backup bucket
resource "google_storage_bucket_iam_member" "backup_writer" {
  bucket = google_storage_bucket.backup_bucket.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${google_service_account.storage_sa.email}"
}

# Bind GKE Service Account (project/backup-sa & production/backup-sa) to GCP Service Account via Workload Identity
resource "google_service_account_iam_member" "workload_identity_binding" {
  service_account_id = google_service_account.storage_sa.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[project/backup-sa]"
}

resource "google_service_account_iam_member" "workload_identity_binding_prod" {
  service_account_id = google_service_account.storage_sa.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[production/backup-sa]"
}

locals {
  labels = {
    environment = "prod"
    service     = "orders"
    managed-by  = "terraform"
    cost-centre = "cost-centre-canary-4471"
  }
}

resource "google_project_service" "apis" {
  for_each = toset([
    "cloudkms.googleapis.com",
    "run.googleapis.com",
    "secretmanager.googleapis.com",
    "servicenetworking.googleapis.com",
    "sqladmin.googleapis.com",
  ])

  service            = each.value
  disable_on_destroy = false
}

resource "google_kms_key_ring" "orders" {
  name     = "orders-prod"
  location = var.region

  depends_on = [google_project_service.apis]
}

resource "google_kms_crypto_key" "data" {
  name            = "orders-data"
  key_ring        = google_kms_key_ring.orders.id
  rotation_period = "7776000s"
  labels          = local.labels

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_service_account" "api" {
  account_id   = "orders-api"
  display_name = "Orders API"

  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret" "payment_api_key" {
  secret_id = "payment-provider-api-key"
  labels    = local.labels

  replication {
    user_managed {
      replicas {
        location = var.region

        customer_managed_encryption {
          kms_key_name = google_kms_crypto_key.data.id
        }
      }
    }
  }

  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_iam_member" "api_reads_key" {
  secret_id = google_secret_manager_secret.payment_api_key.id
  role      = "roles/secretmanager.secretAccessor"
  member    = google_service_account.api.member
}

module "sql" {
  source = "../../modules/gcp-sql"

  name        = "orders-prod"
  region      = var.region
  network_id  = var.network_id
  kms_key_id  = google_kms_crypto_key.data.id
  tier        = "db-custom-4-16384"
  user_labels = local.labels

  depends_on = [google_project_service.apis]
}

module "exports" {
  source = "../../modules/gcp-bucket"

  name       = "acme-orders-prod-exports"
  location   = "EUROPE-WEST2"
  kms_key_id = google_kms_crypto_key.data.id
  labels     = local.labels
}

module "api" {
  source = "../../modules/gcp-run"

  name            = "orders-api"
  region          = var.region
  image           = var.image
  service_account = google_service_account.api.email
  secret_id       = google_secret_manager_secret.payment_api_key.secret_id
  labels          = local.labels

  depends_on = [google_project_service.apis]
}

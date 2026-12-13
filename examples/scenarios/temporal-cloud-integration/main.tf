# The Temporal Cloud cloud integration needs its connection's slug at plan
# time, so a connection it references in the same apply sets one.
resource "chronosphere_temporal_cloud_external_connection" "production" {
  name    = "Temporal Cloud production"
  slug    = "temporal-cloud-production"
  api_key = "XXXXX"
}

resource "chronosphere_temporal_cloud_external_connection" "generated_slug" {
  name    = "Temporal Cloud staging"
  api_key = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Temporal Cloud production"
  provider_type            = "temporal_cloud"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_temporal_cloud_external_connection.production.slug
  provider_config = jsonencode({
    account_id = "a1b2c"
    metrics = {
      metrics_enabled = true
    }
    logs = {
      logs_enabled = true
    }
  })
}

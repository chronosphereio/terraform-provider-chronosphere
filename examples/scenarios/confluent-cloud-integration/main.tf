resource "chronosphere_confluent_cloud_external_connection" "production" {
  name           = "Confluent Cloud production"
  slug           = "confluent-cloud-production"
  api_key_id     = "XXXXX"
  api_key_secret = "XXXXX"
}

# The Confluent Cloud cloud integration needs its connection's slug at plan
# time, so a connection it references in the same apply sets one.
resource "chronosphere_confluent_cloud_external_connection" "staging" {
  name           = "Confluent Cloud staging"
  slug           = "confluent-cloud-staging"
  api_key_id     = "XXXXX"
  api_key_secret = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Confluent Cloud production"
  provider_type            = "confluent_cloud"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_confluent_cloud_external_connection.production.slug
  provider_config = jsonencode({
    exclude_environment_ids = ["env-example"]
  })
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "Confluent Cloud staging"
  provider_type            = "confluent_cloud"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_confluent_cloud_external_connection.staging.slug
  provider_config          = jsonencode({})
}

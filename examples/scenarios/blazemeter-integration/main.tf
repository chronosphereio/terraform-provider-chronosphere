resource "chronosphere_blazemeter_external_connection" "production" {
  name           = "BlazeMeter production"
  slug           = "blazemeter-production"
  api_key_id     = "example-production-key-id"
  api_key_secret = "XXXXX"
}

resource "chronosphere_blazemeter_external_connection" "generated_slug" {
  name           = "BlazeMeter staging"
  api_key_id     = "example-staging-key-id"
  api_key_secret = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "BlazeMeter production"
  provider_type            = "blazemeter"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_blazemeter_external_connection.production.slug
  provider_config          = jsonencode({})
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "BlazeMeter staging"
  provider_type            = "blazemeter"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_blazemeter_external_connection.generated_slug.slug
  provider_config          = jsonencode({})
}

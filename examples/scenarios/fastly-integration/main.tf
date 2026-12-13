resource "chronosphere_fastly_external_connection" "production" {
  name      = "Fastly production"
  slug      = "fastly-production"
  api_token = "XXXXX"
}

resource "chronosphere_fastly_external_connection" "generated_slug" {
  name      = "Fastly staging"
  api_token = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Fastly production"
  provider_type            = "fastly"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_fastly_external_connection.production.slug
  provider_config = jsonencode({
    customer_id = "x4xCwxxJxGCx123Rx5xTx"
    service_ids = ["SU1Z0isxPaozGVKXdv0eY"]
  })
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "Fastly staging"
  provider_type            = "fastly"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_fastly_external_connection.generated_slug.slug
  provider_config = jsonencode({
    customer_id = "x4xCwxxJxGCx123Rx5xTx"
  })
}

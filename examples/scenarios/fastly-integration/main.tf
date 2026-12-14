# The Fastly cloud integration needs its connection's slug at plan time, so a
# connection it references in the same apply sets one. Each integration pins a
# different Fastly account, since a tenant holds one integration per account.
resource "chronosphere_fastly_external_connection" "production" {
  name      = "Fastly production"
  slug      = "fastly-production"
  api_token = "XXXXX"
}

resource "chronosphere_fastly_external_connection" "staging" {
  name      = "Fastly staging"
  slug      = "fastly-staging"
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
  external_connection_slug = chronosphere_fastly_external_connection.staging.slug
  provider_config = jsonencode({
    customer_id = "7yQpLm3RtVz9KbN2wXcD5e"
  })
}

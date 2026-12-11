# The Anthropic cloud integration needs its connection's slug at plan time, so
# a connection it references in the same apply sets one.
resource "chronosphere_anthropic_external_connection" "production" {
  name    = "Anthropic production"
  slug    = "anthropic-production"
  api_key = "XXXXX"
}

resource "chronosphere_anthropic_external_connection" "research" {
  name    = "Anthropic research"
  slug    = "anthropic-research"
  api_key = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Anthropic production"
  provider_type            = "anthropic"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_anthropic_external_connection.production.slug
  provider_config = jsonencode({
    organization_id = "3f2b8c1e-5a4d-4e7b-9c6a-1d2e3f4a5b6c"
  })
}

resource "chronosphere_cloud_integration" "research" {
  name                     = "Anthropic research"
  provider_type            = "anthropic"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_anthropic_external_connection.research.slug
  provider_config = jsonencode({
    organization_id = "8a7c6b5d-4e3f-4a2b-8c1d-0e9f8a7b6c5d"
  })
}

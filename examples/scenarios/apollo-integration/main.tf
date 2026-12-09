resource "chronosphere_apollo_external_connection" "production" {
  name    = "Apollo production"
  slug    = "apollo-production"
  api_key = "service:example-graph:XXXXX"
}

# The Apollo cloud integration needs its connection's slug at plan time, so
# a connection it references in the same apply sets one.
resource "chronosphere_apollo_external_connection" "staging" {
  name    = "Apollo staging"
  slug    = "apollo-staging"
  api_key = "service:example-graph-staging:XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Apollo production"
  provider_type            = "apollo"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_apollo_external_connection.production.slug
  provider_config = jsonencode({
    graph_id = "example-graph"
  })
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "Apollo staging"
  provider_type            = "apollo"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_apollo_external_connection.staging.slug
  provider_config = jsonencode({
    graph_id = "example-graph-staging"
  })
}

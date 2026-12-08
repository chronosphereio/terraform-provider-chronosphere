resource "chronosphere_vercel_external_connection" "production" {
  name         = "Vercel production"
  slug         = "vercel-production"
  access_token = "XXXXX"
}

# The Vercel cloud integration needs its connection's slug at plan time, so
# a connection it references in the same apply sets one.
resource "chronosphere_vercel_external_connection" "staging" {
  name         = "Vercel staging"
  slug         = "vercel-staging"
  access_token = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Vercel production"
  provider_type            = "vercel"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_vercel_external_connection.production.slug
  provider_config = jsonencode({
    team_id             = "team_example"
    exclude_project_ids = ["prj_example_docs"]
  })
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "Vercel staging"
  provider_type            = "vercel"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_vercel_external_connection.staging.slug
  provider_config = jsonencode({
    team_id             = "team_example_staging"
    include_project_ids = ["prj_example_web"]
  })
}

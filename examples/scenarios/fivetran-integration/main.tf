resource "chronosphere_fivetran_external_connection" "production" {
  name       = "Fivetran production"
  slug       = "fivetran-production"
  api_key    = "XXXXX"
  api_secret = "XXXXX"
}

resource "chronosphere_fivetran_external_connection" "generated_slug" {
  name       = "Fivetran staging"
  api_key    = "XXXXX"
  api_secret = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Fivetran production"
  provider_type            = "fivetran"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_fivetran_external_connection.production.slug
  provider_config = jsonencode({
    account_id = "example_account"
  })
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "Fivetran staging"
  provider_type            = "fivetran"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_fivetran_external_connection.generated_slug.slug
  provider_config          = jsonencode({})
}

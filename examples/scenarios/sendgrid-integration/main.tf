resource "chronosphere_sendgrid_external_connection" "production" {
  name    = "SendGrid production"
  slug    = "sendgrid-production"
  api_key = "XXXXX"
}

resource "chronosphere_sendgrid_external_connection" "generated_slug" {
  name    = "SendGrid staging"
  api_key = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "SendGrid production"
  provider_type            = "sendgrid"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_sendgrid_external_connection.production.slug
  provider_config = jsonencode({
    credits_enabled = true
  })
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "SendGrid staging"
  provider_type            = "sendgrid"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_sendgrid_external_connection.generated_slug.slug
  provider_config          = jsonencode({})
}

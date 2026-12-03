resource "chronosphere_salesforce_external_connection" "production" {
  name            = "Salesforce production"
  slug            = "salesforce-production"
  my_domain_host  = "acme.my.salesforce.com"
  consumer_key    = "XXXXX"
  consumer_secret = "XXXXX"
}

resource "chronosphere_salesforce_external_connection" "generated_slug" {
  name            = "Salesforce sandbox"
  my_domain_host  = "acme--uat.sandbox.my.salesforce.com"
  consumer_key    = "XXXXX"
  consumer_secret = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "Salesforce production"
  provider_type            = "salesforce"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_salesforce_external_connection.production.slug
  provider_config          = jsonencode({})
}

resource "chronosphere_cloud_integration" "sandbox" {
  name                     = "Salesforce sandbox"
  provider_type            = "salesforce"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_salesforce_external_connection.generated_slug.slug
  provider_config          = jsonencode({})
}

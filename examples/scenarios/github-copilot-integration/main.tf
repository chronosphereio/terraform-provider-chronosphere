resource "chronosphere_github_external_connection" "production" {
  name                  = "GitHub production"
  slug                  = "github-production"
  personal_access_token = "XXXXX"
}

resource "chronosphere_github_external_connection" "generated_slug" {
  name                  = "GitHub staging"
  personal_access_token = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "GitHub Copilot production"
  provider_type            = "github_copilot"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_github_external_connection.production.slug
  provider_config = jsonencode({
    organization_metrics = {
      organizations_enabled      = true
      organization_logins        = ["example-org"]
      organization_usage_enabled = true
    }
  })
}

resource "chronosphere_cloud_integration" "staging" {
  name                     = "GitHub Copilot staging"
  provider_type            = "github_copilot"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_github_external_connection.generated_slug.slug
  provider_config = jsonencode({
    enterprise_metrics = {
      enterprises_enabled = true
      enterprise_slugs    = ["example-enterprise"]
    }
  })
}

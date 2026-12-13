# The GitLab cloud integration needs its connection's slug at plan time, so a
# connection it references in the same apply sets one.
resource "chronosphere_gitlab_external_connection" "production" {
  name         = "GitLab production"
  slug         = "gitlab-production"
  access_token = "XXXXX"
}

resource "chronosphere_gitlab_external_connection" "generated_slug" {
  name         = "GitLab staging"
  access_token = "XXXXX"
}

resource "chronosphere_cloud_integration" "production" {
  name                     = "GitLab production"
  provider_type            = "gitlab"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_gitlab_external_connection.production.slug
  provider_config = jsonencode({
    group_paths          = ["example-group"]
    project_paths        = ["example-group/api", "example-group/web"]
    project_dora_enabled = true
  })
}

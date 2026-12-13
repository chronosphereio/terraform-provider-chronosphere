variable "gitlab_access_token" {
  type      = string
  sensitive = true
}

resource "chronosphere_gitlab_external_connection" "gitlab" {
  name         = "GitLab"
  access_token = var.gitlab_access_token
}

variable "github_personal_access_token" {
  type      = string
  sensitive = true
}

resource "chronosphere_github_external_connection" "github" {
  name                  = "GitHub"
  personal_access_token = var.github_personal_access_token
}

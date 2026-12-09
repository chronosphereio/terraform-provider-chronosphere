variable "anthropic_admin_api_key" {
  type      = string
  sensitive = true
}

resource "chronosphere_anthropic_external_connection" "anthropic" {
  name    = "Anthropic"
  api_key = var.anthropic_admin_api_key
}

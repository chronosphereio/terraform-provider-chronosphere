variable "fastly_api_token" {
  type      = string
  sensitive = true
}

resource "chronosphere_fastly_external_connection" "fastly" {
  name      = "Fastly"
  api_token = var.fastly_api_token
}

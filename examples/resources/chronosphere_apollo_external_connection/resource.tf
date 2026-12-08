variable "apollo_api_key" {
  type      = string
  sensitive = true
}

resource "chronosphere_apollo_external_connection" "apollo" {
  name    = "Apollo"
  api_key = var.apollo_api_key
}

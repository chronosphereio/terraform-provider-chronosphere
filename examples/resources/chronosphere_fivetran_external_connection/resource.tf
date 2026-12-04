variable "fivetran_api_key" {
  type = string
}

variable "fivetran_api_secret" {
  type      = string
  sensitive = true
}

resource "chronosphere_fivetran_external_connection" "fivetran" {
  name       = "Fivetran"
  api_key    = var.fivetran_api_key
  api_secret = var.fivetran_api_secret
}

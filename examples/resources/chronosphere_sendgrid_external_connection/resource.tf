variable "sendgrid_api_key" {
  type      = string
  sensitive = true
}

resource "chronosphere_sendgrid_external_connection" "sendgrid" {
  name    = "SendGrid"
  api_key = var.sendgrid_api_key
}

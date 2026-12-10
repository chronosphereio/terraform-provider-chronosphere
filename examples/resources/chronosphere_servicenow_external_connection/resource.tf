variable "servicenow_client_id" {
  type = string
}

variable "servicenow_client_secret" {
  type      = string
  sensitive = true
}

resource "chronosphere_servicenow_external_connection" "servicenow" {
  name          = "ServiceNow"
  instance_host = "example.service-now.com"
  client_id     = var.servicenow_client_id
  client_secret = var.servicenow_client_secret
}

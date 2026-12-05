variable "blazemeter_api_key_id" {
  type = string
}

variable "blazemeter_api_key_secret" {
  type      = string
  sensitive = true
}

resource "chronosphere_blazemeter_external_connection" "blazemeter" {
  name           = "BlazeMeter"
  api_key_id     = var.blazemeter_api_key_id
  api_key_secret = var.blazemeter_api_key_secret
}

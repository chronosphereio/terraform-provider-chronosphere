variable "confluent_cloud_api_key_id" {
  type = string
}

variable "confluent_cloud_api_key_secret" {
  type      = string
  sensitive = true
}

resource "chronosphere_confluent_cloud_external_connection" "confluent_cloud" {
  name           = "Confluent Cloud"
  api_key_id     = var.confluent_cloud_api_key_id
  api_key_secret = var.confluent_cloud_api_key_secret
}

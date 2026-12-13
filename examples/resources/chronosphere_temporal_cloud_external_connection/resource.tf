variable "temporal_cloud_api_key" {
  type      = string
  sensitive = true
}

resource "chronosphere_temporal_cloud_external_connection" "temporal_cloud" {
  name    = "Temporal Cloud"
  api_key = var.temporal_cloud_api_key
}

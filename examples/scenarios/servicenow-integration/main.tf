resource "chronosphere_servicenow_external_connection" "production" {
  name          = "ServiceNow production"
  slug          = "servicenow-production"
  instance_host = "example.service-now.com"
  client_id     = "XXXXX"
  client_secret = "XXXXX"
}

# The ServiceNow cloud integration needs its connection's slug at plan time,
# so a connection it references in the same apply sets one.
resource "chronosphere_cloud_integration" "production" {
  name                     = "ServiceNow production"
  provider_type            = "servicenow"
  state                    = "ENABLED"
  external_connection_slug = chronosphere_servicenow_external_connection.production.slug
  provider_config = jsonencode({
    include_categories = ["METRIC_CATEGORY_INCIDENT"]
  })
}

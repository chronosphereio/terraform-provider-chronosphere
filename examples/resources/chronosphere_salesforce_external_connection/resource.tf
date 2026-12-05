variable "salesforce_consumer_key" {
  type = string
}

variable "salesforce_consumer_secret" {
  type      = string
  sensitive = true
}

resource "chronosphere_salesforce_external_connection" "salesforce" {
  name            = "Salesforce"
  my_domain_host  = "acme.my.salesforce.com"
  consumer_key    = var.salesforce_consumer_key
  consumer_secret = var.salesforce_consumer_secret
}

variable "vercel_access_token" {
  type      = string
  sensitive = true
}

resource "chronosphere_vercel_external_connection" "vercel" {
  name         = "Vercel"
  access_token = var.vercel_access_token
}

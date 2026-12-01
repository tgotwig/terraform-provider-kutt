terraform {
  required_providers {
    kutt = {
      source  = "registry.terraform.io/tgotwig/kutt"
      version = "0.0.1"
    }
  }
}

# Set kutt_api_key in dev/tofu/.auto.tfvars; OpenTofu loads it automatically.
variable "kutt_api_key" {
  type        = string
  sensitive   = true
  description = "API key for the existing Kutt user, set in .auto.tfvars."
}

provider "kutt" {
  endpoint = "http://localhost:3000"
  api_key  = var.kutt_api_key
}

data "kutt_user" "current" {}

resource "kutt_link" "example" {
  target      = "https://example.com"
  description = "Managed by OpenTofu"
}

data "kutt_link_stats" "example" {
  link_id = kutt_link.example.id
}

output "kutt_user_email" {
  value = data.kutt_user.current.email
}

output "short_url" {
  value = kutt_link.example.link
}

output "visit_count" {
  value = data.kutt_link_stats.example.visit_count
}

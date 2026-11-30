# Resource: kutt_domain

Registers and deletes a custom domain for the configured Kutt user. Kutt does not support updating a registered domain; changing an argument replaces the resource.

## Example Usage

```terraform
resource "kutt_domain" "example" {
  address = "links.example.com"
}
```

## Argument Reference

- `address` (String, Required) — Lowercase hostname without a scheme, path, or `www` prefix.
- `homepage` (String, Optional) — URL to redirect the domain homepage to.

## Attribute Reference

- `id` — Kutt domain UUID; also used to import an existing domain.
- `created_at` — Creation timestamp.
- `updated_at` — Last update timestamp.

## Import

Import a domain by its Kutt UUID.
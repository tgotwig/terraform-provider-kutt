# Resource: kutt_link

Creates, updates, imports, and deletes a shortened link in Kutt.

## Example Usage

```terraform
resource "kutt_link" "example" {
  target      = "https://example.com"
  description = "Example link"
}
```

## Argument Reference

- `target` (String, Required) — Destination URL.
- `custom_url` (String, Optional) — Short-link path. Omit to let Kutt generate one. Removing a configured custom path replaces the link.
- `description` (String, Optional) — Link description. Removing a configured description replaces the link.
- `expire_in` (String, Optional) — Expiration duration accepted by Kutt, such as `7 days`. Removing an existing expiration is not supported by Kutt.
- `password` (String, Optional, Sensitive) — Password protecting the link.
- `domain` (String, Optional) — Custom domain hostname already registered to the Kutt user. Changing it replaces the link.

## Attribute Reference

- `id` — Kutt link UUID; also used to import an existing link.
- `address` — Short-link path generated or assigned by Kutt.
- `link` — Full shortened URL.
- `created_at` — Creation timestamp.
- `updated_at` — Last update timestamp.
- `visit_count` — Visit count reported by Kutt.

## Import

Import a link by its Kutt UUID.
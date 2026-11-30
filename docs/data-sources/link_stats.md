# Data Source: kutt_link_stats

Reads statistics for a Kutt link.

## Example Usage

```terraform
data "kutt_link_stats" "example" {
  link_id = kutt_link.example.id
}
```

## Argument Reference

- `link_id` (String, Required) — UUID of the Kutt link.

## Attribute Reference

- `address` — Short-link path.
- `link` — Full shortened URL.
- `target` — Destination URL.
- `description` — Link description.
- `visit_count` — Visit count reported by Kutt.
- `stats_json` — Complete Kutt statistics response as JSON.
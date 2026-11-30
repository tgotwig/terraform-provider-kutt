# Data Source: kutt_user

Reads the Kutt user associated with the configured API key.

## Example Usage

```terraform
data "kutt_user" "current" {}
```

## Attribute Reference

- `email` — Email address associated with the API key.
- `domains` — Custom domain hostnames registered to the user.
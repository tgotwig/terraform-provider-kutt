# Kutt Provider

The Kutt provider manages links and custom domains and reads user and link statistics from the Kutt API.

## Provider Configuration

Set `api_key` to an API key for a Kutt user. `endpoint` is optional and defaults to `https://kutt.to`.

```terraform
provider "kutt" {
  endpoint = "https://kutt.to"
  api_key  = var.kutt_api_key
}
```

The API key is sent in the `X-API-KEY` header. Mark the input variable sensitive and provide it through a secure variable source.
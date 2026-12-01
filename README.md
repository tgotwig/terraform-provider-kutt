# terraform-provider-kutt

Inofficial Terraform provider for [Kutt](https://github.com/thedevs-network/kutt).

## 📦 Usage

```terraform
terraform {
  required_providers {
    kutt = {
      source  = "tgotwig/kutt"
      version = "~> 0.1"
    }
  }
}

provider "kutt" {
  endpoint = "https://kutt.to"
  api_key  = var.kutt_api_key
}
```

See [docs/](docs/) for all resources and data sources.

## 🛠️ Development

To run it locally:

1. Run `git submodule update --init` to fetch the Kutt source for the Docker build.
2. Copy `dev/docker/.env.example` to `dev/docker/.env`, set `KUTT_JWT_SECRET` to a random value, and run `task docker:up`.
3. Open `http://localhost:3000`, create or sign in to a Kutt user, and copy its API key from Settings.
4. Copy `dev/tofu/.auto.tfvars.example` to `dev/tofu/.auto.tfvars` and set `kutt_api_key` to that key.
5. Run `task tofu:init`, then `task tofu:plan` and review the changes.
6. Run `task tofu:apply` to create the example link.
7. Run `task tofu:destroy` to remove it, then `task docker:down` to stop Kutt.

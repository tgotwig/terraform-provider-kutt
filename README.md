# terraform-provider-kutt

Inofficial Terraform provider for [Kutt](https://github.com/thedevs-network/kutt), to run it locally:

1. Copy `docker/.env.example` to `docker/.env`, set `KUTT_JWT_SECRET` to a random value, and run `task docker:up`.
2. Open `http://localhost:3000`, create or sign in to a Kutt user, and copy its API key from Settings.
3. Copy `tofu/.auto.tfvars.example` to `tofu/.auto.tfvars` and set `kutt_api_key` to that key.
4. Run `task tofu:init`, then `task tofu:plan` and review the changes.
5. Run `task tofu:apply` to create the example link.
6. Run `task tofu:destroy` to remove it, then `task docker:down` to stop Kutt.

# With staticwebapp_config, a page is deployed to each environment at the
# apply that adds it, before its container app is linked. A preview
# environment only exists after a first deploy to it, and until then linking
# fails. The page is deployed with the app's staticwebapp.config.json, so the
# environment requires sign-in from the start: without it, anyone could reach
# the container app through /api, or the pages of an app without one, until
# the app's own first deploy, which replaces the page.
#
# It runs once for each environment, and again only if the Static Web App is
# made anew. It needs bash and Node where Terraform applies. The deployment
# token is sensitive, so Terraform hides the output of the deploy while it
# runs. When it fails, Terraform shows the output, which doesn't have the token.
#
# The environments are deployed at the same time. The swa CLI downloads its
# deploy binary to ~/.swa the first time it runs, so each deploy gets a home of
# its own. In a shared home they download to the same file at once, and all but
# one fail with "Checksum mismatch for StaticSitesClient".

locals {
  # The version the Playwright runner deploys with, infra/playwright/Dockerfile.
  swa_cli_version = "2.0.10"
}

data "azurerm_client_config" "current" {}

resource "terraform_data" "placeholder" {
  for_each = var.staticwebapp_config == null ? toset([]) : local.environments

  triggers_replace = [azurerm_static_web_app.this.id, each.key]

  provisioner "local-exec" {
    interpreter = ["bash", "-c"]
    command     = <<-EOT
      set -euo pipefail
      dir=$(mktemp -d)
      trap 'rm -rf "$dir"' EXIT
      mkdir "$dir/site" "$dir/home"
      export HOME="$dir/home" USERPROFILE="$dir/home"
      printf '%s' "$STATICWEBAPP_CONFIG" > "$dir/site/staticwebapp.config.json"
      printf '<!DOCTYPE html>\n<title>%s</title>\n<p>Nothing has been deployed to %s yet.</p>\n' "$ENVIRONMENT" "$ENVIRONMENT" > "$dir/site/index.html"
      npx --yes "@azure/static-web-apps-cli@${local.swa_cli_version}" deploy "$dir/site" --env "$ENVIRONMENT" --swa-config-location "$dir/site"
    EOT

    environment = {
      CI                       = "true"
      ENVIRONMENT              = each.key
      STATICWEBAPP_CONFIG      = replace(var.staticwebapp_config, "__TENANT_ID__", data.azurerm_client_config.current.tenant_id)
      SWA_CLI_DEPLOYMENT_TOKEN = azurerm_static_web_app.this.api_key
    }
  }
}

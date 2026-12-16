# With staticwebapp_config, a page is deployed to each environment at the
# apply that adds it, before its container app is linked. A preview
# environment only exists after a first deploy to it, and until then linking
# fails. The page is deployed with the app's staticwebapp.config.json, so the
# environment requires sign-in from the start: without it, anyone could reach
# the container app through /api until the app's own first deploy, which
# replaces the page.
#
# It runs once for each environment, and again only if the Static Web App is
# made anew. It needs bash and Node where Terraform applies. The deployment
# token is sensitive, so Terraform hides the output of the deploy, also when it
# fails.

locals {
  # The version the Playwright runner deploys with, infra/playwright/Dockerfile.
  swa_cli_version = "2.0.10"
}

data "azurerm_client_config" "current" {}

resource "terraform_data" "placeholder" {
  for_each = var.staticwebapp_config == null ? toset([]) : toset(keys(local.api_names))

  triggers_replace = [azurerm_static_web_app.this.id, each.key]

  provisioner "local-exec" {
    interpreter = ["bash", "-c"]
    command     = <<-EOT
      set -euo pipefail
      dir=$(mktemp -d)
      trap 'rm -rf "$dir"' EXIT
      printf '%s' "$STATICWEBAPP_CONFIG" > "$dir/staticwebapp.config.json"
      printf '<!DOCTYPE html>\n<title>%s</title>\n<p>Nothing has been deployed to %s yet.</p>\n' "$ENVIRONMENT" "$ENVIRONMENT" > "$dir/index.html"
      npx --yes "@azure/static-web-apps-cli@${local.swa_cli_version}" deploy "$dir" --env "$ENVIRONMENT" --swa-config-location "$dir"
    EOT

    environment = {
      CI                       = "true"
      ENVIRONMENT              = each.key
      STATICWEBAPP_CONFIG      = replace(var.staticwebapp_config, "__TENANT_ID__", data.azurerm_client_config.current.tenant_id)
      SWA_CLI_DEPLOYMENT_TOKEN = azurerm_static_web_app.this.api_key
    }
  }
}

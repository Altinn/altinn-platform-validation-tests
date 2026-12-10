# The report server, report-server/, serves the files of the reports from the
# blob container playwright-artifacts. Each environment of the Static Web App,
# production and the preview environments, passes /api/* on to a report server
# of its own: an environment links one backend, and a container app can be
# linked to only one place. They run in the Container Apps environment the
# container apps of this repository share, made in infra/container-apps, and
# scale to zero, so the four cost nothing while nobody opens a report.

locals {
  report_servers = merge(
    { production = "playwright-report-server" },
    { for env in var.preview_environments : env => "playwright-report-server-${env}" },
  )
}

data "azurerm_container_app_environment" "shared" {
  name                = "validation-tests-apps"
  resource_group_name = "validation-tests-container-apps-rg"
}

data "azurerm_container_registry" "images" {
  name                = var.container_registry_name
  resource_group_name = var.container_registry_resource_group_name
}

# The identity the report servers pull their image with.
resource "azurerm_user_assigned_identity" "report_server" {
  name                = "playwright-report-server"
  resource_group_name = azurerm_resource_group.playwright.name
  location            = azurerm_resource_group.playwright.location
}

resource "azurerm_role_assignment" "report_server_acr_pull" {
  scope                = data.azurerm_container_registry.images.id
  role_definition_name = "AcrPull"
  principal_id         = azurerm_user_assigned_identity.report_server.principal_id
  principal_type       = "ServicePrincipal"
}

resource "azurerm_container_app" "report_server" {
  for_each = local.report_servers

  name                         = each.value
  resource_group_name          = azurerm_resource_group.playwright.name
  container_app_environment_id = data.azurerm_container_app_environment.shared.id
  revision_mode                = "Single"

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.report_server.id]
  }

  registry {
    server   = data.azurerm_container_registry.images.login_server
    identity = azurerm_user_assigned_identity.report_server.id
  }

  secret {
    name  = "storage-key"
    value = azurerm_storage_account.playwright_reports.primary_access_key
  }

  # External, since the Static Web App reaches it over the internet; the link
  # turns away requests that do not come through it.
  ingress {
    external_enabled = true
    target_port      = 8080

    traffic_weight {
      latest_revision = true
      percentage      = 100
    }
  }

  template {
    min_replicas = 0
    max_replicas = 1

    container {
      name = "report-server"
      # The deploy workflow sets the image, pinned by digest, on every deploy,
      # so Terraform only gives the first one.
      image  = "${data.azurerm_container_registry.images.login_server}/playwright-report-server:latest"
      cpu    = 0.25
      memory = "0.5Gi"

      env {
        name  = "AZURE_STORAGE_ACCOUNT"
        value = azurerm_storage_account.playwright_reports.name
      }
      env {
        name  = "AZURE_STORAGE_CONTAINER"
        value = azurerm_storage_container.playwright_artifacts.name
      }
      env {
        name        = "AZURE_STORAGE_KEY"
        secret_name = "storage-key"
      }
    }
  }

  lifecycle {
    ignore_changes = [template[0].container[0].image]
  }

  depends_on = [azurerm_role_assignment.report_server_acr_pull]
}

# Requests for /api/* in production go to its report server, with /api still
# on the path. Linking also sets up sign-in on the container app, outside
# Terraform, so it answers only requests that come through the Static Web App.
resource "azapi_resource" "report_server_link" {
  type      = "Microsoft.Web/staticSites/linkedBackends@2024-04-01"
  name      = "report-server"
  parent_id = azurerm_static_web_app.playwrightreports.id

  body = {
    properties = {
      backendResourceId = azurerm_container_app.report_server["production"].id
      region            = data.azurerm_container_app_environment.shared.location
    }
  }
}

# The same for each preview environment. An environment is made by the first
# swa deploy --env to it from run-playwright-tests.sh, so it must exist before
# this is applied.
resource "azapi_resource" "report_server_link_preview" {
  for_each = var.preview_environments

  type      = "Microsoft.Web/staticSites/builds/linkedBackends@2024-04-01"
  name      = "report-server"
  parent_id = "${azurerm_static_web_app.playwrightreports.id}/builds/${each.key}"

  body = {
    properties = {
      backendResourceId = azurerm_container_app.report_server[each.key].id
      region            = data.azurerm_container_app_environment.shared.location
    }
  }
}

# The deploy workflow moves the report servers to the image it built. Join on
# the shared environment, which that also needs, is given in
# infra/container-apps.
resource "azurerm_role_assignment" "report_server_deployer" {
  for_each = azurerm_container_app.report_server

  scope                = each.value.id
  role_definition_name = "Contributor"
  principal_id         = var.deployer_object_id
  principal_type       = "ServicePrincipal"
}

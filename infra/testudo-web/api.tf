# testudo serve, the API behind the page, as a container app that scales to
# zero when nobody uses it. The Static Web App passes /api/* on to it, and
# linking the two (web.tf) makes it answer only requests that come through the
# Static Web App.

# The environment the container apps of this repository share, with its logs,
# made in infra/container-apps.
data "azurerm_container_app_environment" "shared" {
  name                = "validation-tests-apps"
  resource_group_name = "validation-tests-container-apps-rg"
}

data "azurerm_container_registry" "images" {
  name                = var.container_registry_name
  resource_group_name = var.container_registry_resource_group_name
}

# The identity testudo serve pulls its image and reads its configuration with.
resource "azurerm_user_assigned_identity" "testudo" {
  name                = "testudo"
  resource_group_name = azurerm_resource_group.testudo.name
  location            = azurerm_resource_group.testudo.location
}

resource "azurerm_role_assignment" "testudo_acr_pull" {
  scope                = data.azurerm_container_registry.images.id
  role_definition_name = "AcrPull"
  principal_id         = azurerm_user_assigned_identity.testudo.principal_id
  principal_type       = "ServicePrincipal"
}

resource "azurerm_container_app" "testudo" {
  name                         = "testudo"
  resource_group_name          = azurerm_resource_group.testudo.name
  container_app_environment_id = data.azurerm_container_app_environment.shared.id
  revision_mode                = "Single"

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.testudo.id]
  }

  registry {
    server   = data.azurerm_container_registry.images.login_server
    identity = azurerm_user_assigned_identity.testudo.id
  }

  # Mounted as the file /config/testudo-config. A secret name cannot have a
  # dot, so testudo reads the file without an extension as YAML.
  secret {
    name                = "testudo-config"
    key_vault_secret_id = azurerm_key_vault_secret.testudo_config.versionless_id
    identity            = azurerm_user_assigned_identity.testudo.id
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
    # No replica runs, and nothing is paid, while nobody uses the page. The
    # first request after that waits a few seconds for one to start.
    min_replicas = 0
    max_replicas = 1

    container {
      name = "testudo"
      # The Deploy testudo workflow sets the image, pinned by digest, on every
      # deploy, so Terraform only gives the first one.
      image  = "${data.azurerm_container_registry.images.login_server}/testudo:latest"
      args   = ["serve", "--addr", ":8080", "--config", "/config/testudo-config", "--path-prefix", "/api"]
      cpu    = 0.25
      memory = "0.5Gi"

      volume_mounts {
        name = "config"
        path = "/config"
      }
    }

    volume {
      name         = "config"
      storage_type = "Secret"
    }
  }

  lifecycle {
    ignore_changes = [template[0].container[0].image]
  }

  depends_on = [azurerm_role_assignment.testudo_acr_pull]
}

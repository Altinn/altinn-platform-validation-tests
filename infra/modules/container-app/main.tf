# An app in a Container Apps environment, by default the one the apps of this
# repository share, optionally behind a Static Web App. See README.md.

data "azurerm_container_app_environment" "this" {
  name                = var.container_app_environment_name
  resource_group_name = var.container_app_environment_resource_group_name
}

data "azurerm_container_registry" "this" {
  name                = var.container_registry_name
  resource_group_name = var.container_registry_resource_group_name
}

# The identity the app pulls its image and reads its Key Vault secrets with.
resource "azurerm_user_assigned_identity" "this" {
  name                = var.name
  resource_group_name = var.resource_group_name
  location            = var.location
}

resource "azurerm_role_assignment" "acr_pull" {
  scope                = data.azurerm_container_registry.this.id
  role_definition_name = "AcrPull"
  principal_id         = azurerm_user_assigned_identity.this.principal_id
  principal_type       = "ServicePrincipal"
}

resource "azurerm_key_vault_access_policy" "this" {
  count = length(var.key_vault_secrets) > 0 ? 1 : 0

  key_vault_id       = var.key_vault_id
  tenant_id          = azurerm_user_assigned_identity.this.tenant_id
  object_id          = azurerm_user_assigned_identity.this.principal_id
  secret_permissions = ["Get"]
}

resource "azurerm_container_app" "this" {
  name                         = var.name
  resource_group_name          = var.resource_group_name
  container_app_environment_id = data.azurerm_container_app_environment.this.id
  revision_mode                = "Single"

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.this.id]
  }

  registry {
    server   = data.azurerm_container_registry.this.login_server
    identity = azurerm_user_assigned_identity.this.id
  }

  dynamic "secret" {
    # The names are not secret, only the values.
    for_each = nonsensitive(toset(keys(var.secrets)))

    content {
      name  = secret.value
      value = var.secrets[secret.value]
    }
  }

  dynamic "secret" {
    for_each = var.key_vault_secrets

    content {
      name                = secret.key
      key_vault_secret_id = secret.value
      identity            = azurerm_user_assigned_identity.this.id
    }
  }

  # External, so a Static Web App can reach it over the internet; the link
  # turns away requests that do not come through it.
  ingress {
    external_enabled = true
    target_port      = var.target_port

    traffic_weight {
      latest_revision = true
      percentage      = 100
    }
  }

  template {
    min_replicas = var.min_replicas
    max_replicas = var.max_replicas

    container {
      name = var.name
      # The deploy workflow sets the image, pinned by digest, on every deploy,
      # so Terraform only gives the first one.
      image  = "${data.azurerm_container_registry.this.login_server}/${var.image}:latest"
      args   = var.args
      cpu    = var.cpu
      memory = var.memory

      dynamic "env" {
        for_each = var.env

        content {
          name  = env.key
          value = env.value
        }
      }

      dynamic "env" {
        for_each = var.secret_env

        content {
          name        = env.key
          secret_name = env.value
        }
      }

      dynamic "volume_mounts" {
        for_each = var.secret_volume_path == null ? [] : [var.secret_volume_path]

        content {
          name = "secrets"
          path = volume_mounts.value
        }
      }
    }

    dynamic "volume" {
      for_each = var.secret_volume_path == null ? [] : [var.secret_volume_path]

      content {
        name         = "secrets"
        storage_type = "Secret"
      }
    }
  }

  lifecycle {
    ignore_changes = [template[0].container[0].image]
  }

  depends_on = [azurerm_role_assignment.acr_pull, azurerm_key_vault_access_policy.this]
}

# Requests for /api/* in the Static Web App, or in one of its preview
# environments, go to the app, with /api still on the path. Linking also sets
# up sign-in on the container app, outside Terraform, so it answers only
# requests that come through the Static Web App. A container app can be linked
# to only one place.
resource "azapi_resource" "static_web_app_link" {
  count = var.static_web_app == null ? 0 : 1

  type      = var.static_web_app.environment == null ? "Microsoft.Web/staticSites/linkedBackends@2024-04-01" : "Microsoft.Web/staticSites/builds/linkedBackends@2024-04-01"
  name      = var.name
  parent_id = var.static_web_app.environment == null ? var.static_web_app.id : "${var.static_web_app.id}/builds/${var.static_web_app.environment}"

  body = {
    properties = {
      backendResourceId = azurerm_container_app.this.id
      region            = data.azurerm_container_app_environment.this.location
    }
  }
}

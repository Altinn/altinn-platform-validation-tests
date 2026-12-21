# The app behind /api: a container app for production and for each preview
# environment, since an environment links one backend, and a container app can
# be linked to only one place. They share one identity and run in the Container
# Apps environment the apps of this repository share. Without api_name there is
# none of it, and the Static Web App serves only its pages.

locals {
  api_enabled = var.api_name != null

  api_names = local.api_enabled ? merge(
    { production = var.api_name },
    { for env in var.preview_environments : env => "${var.api_name}-${env}" },
  ) : {}

  # The registry is in another subscription than the resources, which the
  # azurerm provider can't read from, so it isn't looked up. Its subscription
  # and resource group are null without api_name, and a null can't go in a
  # string, so the ID is null then too.
  container_registry_id           = local.api_enabled ? "/subscriptions/${var.container_registry_subscription_id}/resourceGroups/${var.container_registry_resource_group_name}/providers/Microsoft.ContainerRegistry/registries/${var.container_registry_name}" : null
  container_registry_login_server = "${var.container_registry_name}.azurecr.io"
}

data "azurerm_container_app_environment" "this" {
  count = local.api_enabled ? 1 : 0

  name                = var.container_app_environment_name
  resource_group_name = var.container_app_environment_resource_group_name
}

# The identity the container apps pull their image and read their Key Vault
# secrets with.
resource "azurerm_user_assigned_identity" "api" {
  count = local.api_enabled ? 1 : 0

  name                = var.api_name
  resource_group_name = var.resource_group_name
  location            = var.location
}

resource "azurerm_role_assignment" "acr_pull" {
  count = local.api_enabled ? 1 : 0

  scope                = local.container_registry_id
  role_definition_name = "AcrPull"
  principal_id         = azurerm_user_assigned_identity.api[0].principal_id
  principal_type       = "ServicePrincipal"
}

resource "azurerm_key_vault_access_policy" "api" {
  count = local.api_enabled && length(var.api_key_vault_secrets) > 0 ? 1 : 0

  key_vault_id       = var.api_key_vault_id
  tenant_id          = azurerm_user_assigned_identity.api[0].tenant_id
  object_id          = azurerm_user_assigned_identity.api[0].principal_id
  secret_permissions = ["Get"]
}

resource "azurerm_container_app" "api" {
  for_each = local.api_names

  name                         = each.value
  resource_group_name          = var.resource_group_name
  container_app_environment_id = data.azurerm_container_app_environment.this[0].id
  revision_mode                = "Single"

  # The environment has workload profiles, so Azure puts every app on one, the
  # Consumption profile it declares when none is given. Without it here, every
  # plan tries to remove it.
  workload_profile_name = "Consumption"

  identity {
    type         = "UserAssigned"
    identity_ids = [azurerm_user_assigned_identity.api[0].id]
  }

  registry {
    server   = local.container_registry_login_server
    identity = azurerm_user_assigned_identity.api[0].id
  }

  dynamic "secret" {
    # The names are not secret, only the values.
    for_each = nonsensitive(toset(keys(var.api_secrets)))

    content {
      name  = secret.value
      value = var.api_secrets[secret.value]
    }
  }

  dynamic "secret" {
    for_each = var.api_key_vault_secrets

    content {
      name                = secret.key
      key_vault_secret_id = secret.value
      identity            = azurerm_user_assigned_identity.api[0].id
    }
  }

  # External, so the Static Web App can reach it over the internet; the link
  # turns away requests that do not come through it.
  ingress {
    external_enabled = true
    target_port      = var.api_target_port

    traffic_weight {
      latest_revision = true
      percentage      = 100
    }
  }

  template {
    min_replicas = var.api_min_replicas
    max_replicas = var.api_max_replicas

    container {
      name = var.api_name
      # The deploy workflow sets the image, pinned by digest, on every deploy,
      # so Terraform only gives the first one.
      image  = "${local.container_registry_login_server}/${var.api_image}:latest"
      args   = var.api_args
      cpu    = var.api_cpu
      memory = var.api_memory

      dynamic "env" {
        for_each = var.api_env

        content {
          name  = env.key
          value = env.value
        }
      }

      dynamic "env" {
        for_each = var.api_secret_env

        content {
          name        = env.key
          secret_name = env.value
        }
      }

      dynamic "volume_mounts" {
        for_each = var.api_secret_volume_path == null ? [] : [var.api_secret_volume_path]

        content {
          name = "secrets"
          path = volume_mounts.value
        }
      }
    }

    dynamic "volume" {
      for_each = var.api_secret_volume_path == null ? [] : [var.api_secret_volume_path]

      content {
        name         = "secrets"
        storage_type = "Secret"
      }
    }
  }

  lifecycle {
    ignore_changes = [template[0].container[0].image]
  }

  depends_on = [azurerm_role_assignment.acr_pull, azurerm_key_vault_access_policy.api]
}

# Requests for /api/* in an environment go to its container app, with /api
# still on the path. Linking also sets up sign-in on the container app, outside
# Terraform, so it answers only requests that come through the Static Web App.
resource "azapi_resource" "api_link" {
  for_each = local.api_names

  type      = each.key == "production" ? "Microsoft.Web/staticSites/linkedBackends@2024-04-01" : "Microsoft.Web/staticSites/builds/linkedBackends@2024-04-01"
  name      = each.value
  parent_id = each.key == "production" ? azurerm_static_web_app.this.id : "${azurerm_static_web_app.this.id}/builds/${each.key}"

  body = {
    properties = {
      backendResourceId = azurerm_container_app.api[each.key].id
      region            = data.azurerm_container_app_environment.this[0].location
    }
  }

  # The environment must exist, and require sign-in, before /api leads to the
  # container app. See placeholder.tf.
  depends_on = [terraform_data.placeholder]
}

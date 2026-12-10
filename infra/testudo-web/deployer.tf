# The Deploy testudo workflow moves testudo serve to the image it built, and
# uploads the page with the deployment token of the Static Web App. It signs in
# as the service principal of the GitHub environment test. Join on the shared
# Container Apps environment, which updating the container app also needs, is
# given in infra/container-apps.
resource "azurerm_role_assignment" "deployer" {
  for_each = {
    container_app  = azurerm_container_app.testudo.id
    static_web_app = azurerm_static_web_app.testudo.id
  }

  scope                = each.value
  role_definition_name = "Contributor"
  principal_id         = var.deployer_object_id
  principal_type       = "ServicePrincipal"
}

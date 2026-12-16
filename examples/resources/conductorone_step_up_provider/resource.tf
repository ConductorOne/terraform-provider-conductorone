resource "conductorone_step_up_provider" "my_step_up_provider" {
  client_id     = "...my_client_id..."
  client_secret = "...my_client_secret..."
  delete_step_up_provider_request = {
    # ...
  }
  display_name = "...my_display_name..."
  issuer_url   = "...my_issuer_url..."
  microsoft = {
    conditional_access_ids = [
      "..."
    ]
    require_fresh_authentication = false
    tenant                       = "...my_tenant..."
    validation_mode              = "MICROSOFT_VALIDATION_MODE_UNSPECIFIED"
  }
  oauth2 = {
    acr_values = [
      "..."
    ]
  }
}
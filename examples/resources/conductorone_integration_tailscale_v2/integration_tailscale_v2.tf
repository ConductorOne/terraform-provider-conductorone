resource "conductorone_integration_tailscale_v2" "tailscale_v2" {
  app_id = conductorone_app.tailscale_v2.id
  user_ids = [
    conductorone_user.admin.id
  ]
  api_key_flow_group = {
    api_key                  = "..."
    tailnet                  = "..."
    ignore_ephemeral_devices = false
  }
}

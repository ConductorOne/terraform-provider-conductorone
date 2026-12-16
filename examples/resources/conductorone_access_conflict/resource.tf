resource "conductorone_access_conflict" "my_access_conflict" {
  description  = "...my_description..."
  display_name = "...my_display_name..."
  notification_config = {
    email_notifications = {
      enabled = false
      identity_user_ids = [
        "..."
      ]
    }
    slack_notifications = {
      allow_private_channel_fallback = true
      channel_id                     = "...my_channel_id..."
      channel_name                   = "...my_channel_name..."
      enabled                        = true
    }
  }
  rule = {
    holds_a_without_b = {
      # ...
    }
    holds_both = {
      # ...
    }
  }
  severity = "FINDING_SEVERITY_UNSPECIFIED"
}
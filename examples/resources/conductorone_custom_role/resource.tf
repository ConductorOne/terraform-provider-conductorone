resource "conductorone_custom_role" "my_customrole" {
  custom_role_service_delete_request = {
    # ...
  }
  definition = {
    description  = "...my_description..."
    display_name = "...my_display_name..."
    id           = "...my_id..."
    rules = [
      {
        actions = [
          "..."
        ]
        id            = "...my_id..."
        resource_type = "...my_resource_type..."
        when = [
          {
            args = {
              key = "value"
            }
            name = "...my_name..."
          }
        ]
      }
    ]
    schema_version = 3
  }
  preview_id      = "...my_preview_id..."
  reason          = "...my_reason..."
  remove_bindings = true
}
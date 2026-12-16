resource "conductorone_directory" "my_directory" {
  all = {
    # ...
  }
  app_id = "...my_app_id..."
  cel_expression = {
    expression = "...my_expression..."
  }
  merge_config = {
    match_cases = [
      {
        app_user_key_cel = "...my_app_user_key_cel..."
        user_key_cel     = "...my_user_key_cel..."
      }
    ]
  }
  merge_rules = {
    rules = [
      {
        builtin = {
          kind = "DIRECTORY_MERGE_BUILTIN_KIND_UNSPECIFIED"
        }
        custom = {
          app_user_key_cel = "...my_app_user_key_cel..."
          description      = "...my_description..."
          display_name     = "...my_display_name..."
          user_key_cel     = "...my_user_key_cel..."
        }
        enabled = true
        id      = "...my_id..."
      }
    ]
  }
}
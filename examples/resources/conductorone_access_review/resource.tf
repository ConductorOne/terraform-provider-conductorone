resource "conductorone_access_review" "my_access_review" {
  completion_date = "2020-03-30T12:47:51.525Z"
  description     = "...my_description..."
  display_name    = "...my_display_name..."
  duplicate_from  = "...my_duplicate_from..."
  notification_config = {
    send_close     = true
    send_kickoff   = true
    send_reminders = true
  }
  owner_ids = [
    "..."
  ]
  policy_id  = "...my_policy_id..."
  scope_type = "ACCESS_REVIEW_SCOPE_TYPE_UNSPECIFIED"
  scope_v2 = {
    access_profile_review_dimensions = {
      composition           = true
      membership_criteria   = true
      membership_exceptions = false
    }
    account_cel_expression = {
      expression = "...my_expression..."
    }
    account_criteria = {
      account_domain = "APP_USER_DOMAIN_UNSPECIFIED"
      account_types = [
        "APP_USER_TYPE_USER"
      ]
      app_user_statuses = [
        "APP_USER_STATUS_DELETED"
      ]
      no_account_owner = false
    }
    all_access_conflicts = {
      # ...
    }
    all_accounts = {
      # ...
    }
    all_grants = {
      # ...
    }
    all_users = {
      # ...
    }
    app_access = {
      # ...
    }
    app_selection_criteria = {
      annotation_matches = [
        {
          key   = "...my_key..."
          value = "...my_value..."
        }
      ]
      app_ids = [
        "..."
      ]
      compliance_framework_attribute_value_ids = [
        "..."
      ]
      resource_profile_matches = [
        {
          key   = "...my_key..."
          value = "...my_value..."
        }
      ]
      resource_type_refs = [
        {
          app_id = "...my_app_id..."
          id     = "...my_id..."
        }
      ]
      risk_level_attribute_value_ids = [
        "..."
      ]
    }
    cel_expression = {
      expression = "...my_expression..."
    }
    excluded_app_selection_criteria = {
      annotation_matches = [
        {
          key   = "...my_key..."
          value = "...my_value..."
        }
      ]
      app_ids = [
        "..."
      ]
      compliance_framework_attribute_value_ids = [
        "..."
      ]
      resource_profile_matches = [
        {
          key   = "...my_key..."
          value = "...my_value..."
        }
      ]
      resource_type_refs = [
        {
          app_id = "...my_app_id..."
          id     = "...my_id..."
        }
      ]
      risk_level_attribute_value_ids = [
        "..."
      ]
    }
    excluded_resource_type_selections = {
      # ...
    }
    excluded_specific_resources = {
      # ...
    }
    grants_by_criteria = {
      access_profile_filter = {
        excluded_access_profile_ids = [
          "..."
        ]
        filter_type = "ACCESS_PROFILE_FILTER_TYPE_INCLUDE_SPECIFIC"
        included_access_profile_ids = [
          "..."
        ]
      }
      days_since_added     = "...my_days_since_added..."
      days_since_last_used = "...my_days_since_last_used..."
      days_since_reviewed  = "...my_days_since_reviewed..."
      grants_added_between = {
        end_date   = "2022-12-25T07:11:28.277Z"
        start_date = "2021-01-02T17:22:33.937Z"
      }
      source_filter    = "GRANT_SOURCE_FILTER_UNSPECIFIED"
      type_filter      = "GRANT_FILTER_TYPE_PERMANENT"
      used_within_last = "...my_used_within_last..."
    }
    principal_type_filter = "PRINCIPAL_TYPE_FILTER_UNSPECIFIED"
    resource_selection = {
      # ...
    }
    resource_type_selections = {
      # ...
    }
    scope_role_selection = {
      # ...
    }
    selected_users = {
      user_ids = [
        "..."
      ]
    }
    specific_access_conflicts = {
      # ...
    }
    specific_access_profiles = {
      # ...
    }
    specific_resources = {
      # ...
    }
    user_criteria = {
      group_app_entitlements_ref = [
        {
          app_id = "...my_app_id..."
          id     = "...my_id..."
        }
      ]
      manager_user_ids = [
        "..."
      ]
      multi_user_profile_attributes = {
        key = {
          values = [
            {
              value = "...my_value..."
            }
          ]
        }
      }
      user_status = [
        "DISABLED"
      ]
    }
  }
}
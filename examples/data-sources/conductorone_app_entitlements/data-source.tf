data "conductorone_app_entitlements" "my_app_entitlements" {
  access_review_id                   = "...my_access_review_id..."
  alias                              = "...my_alias..."
  allow_automation_enabled_c1_groups = false
  annotation_matches = [
    {
      key   = "...my_key..."
      value = "...my_value..."
    }
  ]
  app_ids = [
    "..."
  ]
  app_resource_type_refs = [
    {
      app_id = "...my_app_id..."
      id     = "...my_id..."
    }
  ]
  app_user_ids = [
    "..."
  ]
  compliance_framework_ids = [
    "..."
  ]
  display_name = "...my_display_name..."
  entitlement_slugs = [
    "..."
  ]
  exclude_app_ids = [
    "..."
  ]
  exclude_app_user_ids = [
    "..."
  ]
  exclude_automation_enabled           = true
  exclude_immutable                    = false
  exclude_non_role_profile_memberships = true
  exclude_resource_type_ids = [
    "..."
  ]
  excluded_entitlement_refs = [
    {
      app_id = "...my_app_id..."
      id     = "...my_id..."
    }
  ]
  include_deleted = false
  is_automated    = false
  membership_type = [
    "APP_ENTITLEMENT_MEMBERSHIP_TYPE_OWNER"
  ]
  only_get_expiring = true
  owner_user_ids = [
    "..."
  ]
  page_size  = 5
  page_token = "...my_page_token..."
  policy_refs = [
    {
      id = "...my_id..."
    }
  ]
  query = "...my_query..."
  refs = [
    {
      app_id = "...my_app_id..."
      id     = "...my_id..."
    }
  ]
  request_schema_ids = [
    "..."
  ]
  resource_ids = [
    "..."
  ]
  resource_profile_matches = [
    {
      key   = "...my_key..."
      value = "...my_value..."
    }
  ]
  resource_trait_ids = [
    "..."
  ]
  resource_type_ids = [
    "..."
  ]
  risk_level_ids = [
    "..."
  ]
  source_connector_id = "...my_source_connector_id..."
}
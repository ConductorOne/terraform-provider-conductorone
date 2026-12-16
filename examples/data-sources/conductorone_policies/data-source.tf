data "conductorone_policies" "my_policies" {
  display_name = "...my_display_name..."
  exclude_policy_ids = [
    "..."
  ]
  include_access_profile_owner_policy = false
  include_deleted                     = false
  page_size                           = 8
  page_token                          = "...my_page_token..."
  policy_types = [
    "POLICY_TYPE_CERTIFY"
  ]
  query = "...my_query..."
  refs = [
    {
      id = "...my_id..."
    }
  ]
  scope_app_entitlement_id = "...my_scope_app_entitlement_id..."
  scope_app_id             = "...my_scope_app_id..."
  scope_object_type        = "POLICY_SCOPE_OBJECT_TYPE_UNSPECIFIED"
  scope_slot               = "POLICY_SCOPE_SLOT_UNSPECIFIED"
  scope_view               = "POLICY_SCOPE_VIEW_GLOBAL"
}
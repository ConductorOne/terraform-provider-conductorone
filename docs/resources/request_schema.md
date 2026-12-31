---
page_title: "conductorone_request_schema Resource - terraform-provider-conductorone"
subcategory: ""
description: |-
  RequestSchema Resource
---

# conductorone_request_schema (Resource)

RequestSchema Resource

This resource allows you to create and configure a request schema in ConductorOne.
When creating a policy you must provide a name and at least one field. 

## Example Usage

```terraform
resource "conductorone_request_schema" "my_request_schema" {
  description = "...my_description..."
  field_groups = [
    {
      default      = false
      display_name = "...my_display_name..."
      fields = [
        "..."
      ]
      help_text = "...my_help_text..."
      name      = "...my_name..."
    }
  ]
  field_relationships = [
    {
      at_least_one = {
        # ...
      }
      dependent_on = {
        dependencies = [
          {
            field_name = "...my_field_name..."
            values = [
              "..."
            ]
          }
        ]
        dependency_field_names = [
          "..."
        ]
      }
      field_names = [
        "..."
      ]
      mutually_exclusive = {
        # ...
      }
      required_together = {
        # ...
      }
    }
  ]
  fields = [
    {
      admin_config = {
        default_value_cel = "...my_default_value_cel..."
        show_to_user      = false
      }
      bool_field = {
        checkbox_field = {
          # ...
        }
        default_value = true
        rules = {
          const = true
        }
        toggle_field = {
          # ...
        }
      }
      description  = "...my_description..."
      display_name = "...my_display_name..."
      file_field = {
        accepted_file_types = [
          "..."
        ]
        file_input_field = {
          # ...
        }
        max_file_size = "...my_max_file_size..."
      }
      int64_field = {
        default_value = "...my_default_value..."
        number_field = {
          max_value = "...my_max_value..."
          min_value = "...my_min_value..."
          step      = "...my_step..."
        }
        placeholder = "...my_placeholder..."
        rules = {
          const        = "...my_const..."
          gt           = "...my_gt..."
          gte          = "...my_gte..."
          ignore_empty = false
          in = [
            "..."
          ]
          lt  = "...my_lt..."
          lte = "...my_lte..."
          not_in = [
            "..."
          ]
        }
      }
      name = "...my_name..."
      oauth2_field = {
        oauth2_field_view = {
          # ...
        }
      }
      read_only = true
      required  = false
      shared_config = {
        default_value_cel        = "...my_default_value_cel..."
        input_transformation_cel = "...my_input_transformation_cel..."
        lock_default_values      = true
      }
      string_field = {
        date_field = {
          default_to_today    = false
          max_date            = "...my_max_date..."
          max_days_from_today = 10
          min_date            = "...my_min_date..."
          min_days_from_today = 4
        }
        default_value = "...my_default_value..."
        password_field = {
          multiline = false
        }
        picker_field = {
          app_user_picker = {
            app_id = "...my_app_id..."
          }
          c1_user_picker = {
            exclude_user_ids = [
              "..."
            ]
            include_deactivated = true
            user_ids = [
              "..."
            ]
          }
          resource_picker = {
            app_id           = "...my_app_id..."
            resource_type_id = "...my_resource_type_id..."
          }
        }
        placeholder         = "...my_placeholder..."
        regex_error_message = "...my_regex_error_message..."
        rules = {
          address      = true
          const        = "...my_const..."
          contains     = "...my_contains..."
          email        = false
          hostname     = true
          ignore_empty = true
          in = [
            "..."
          ]
          ip           = true
          ipv4         = true
          ipv6         = true
          len_bytes    = "...my_len_bytes..."
          length       = "...my_length..."
          max_bytes    = "...my_max_bytes..."
          max_len      = "...my_max_len..."
          min_bytes    = "...my_min_bytes..."
          min_len      = "...my_min_len..."
          not_contains = "...my_not_contains..."
          not_in = [
            "..."
          ]
          pattern          = "...my_pattern..."
          prefix           = "...my_prefix..."
          strict           = true
          suffix           = "...my_suffix..."
          uri              = false
          uri_ref          = true
          uuid             = false
          well_known_regex = "HTTP_HEADER_NAME"
        }
        select_field = {
          options = [
            {
              description  = "...my_description..."
              display_name = "...my_display_name..."
              value        = "...my_value..."
            }
          ]
          type = "SELECT_TYPE_RADIO"
        }
        text_field = {
          multiline = false
          suffix    = "...my_suffix..."
        }
        text_field_with_presets = {
          multiline = true
          presets = [
            {
              display_name = "...my_display_name..."
              value        = "...my_value..."
            }
          ]
        }
      }
      string_map_field = {
        default_value = {
          key = "value"
        }
        rules = {
          is_required    = false
          validate_empty = false
        }
        secret = true
      }
      user_config = {
        input_transformation_cel = "...my_input_transformation_cel..."
      }
    }
  ]
  justification_visibility = "JUSTIFICATION_VISIBILITY_HIDE"
  name                     = "...my_name..."
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `description` (String) An optional description of the request schema's purpose.
- `field_groups` (Attributes List) Logical groupings of fields for display purposes. (see [below for nested schema](#nestedatt--field_groups))
- `field_relationships` (Attributes List) Dependencies between fields that control conditional visibility or validation. (see [below for nested schema](#nestedatt--field_relationships))
- `fields` (Attributes List) The form fields that users must fill out when requesting access. Fields are optional; a form with no fields can still control whether the justification field is shown. (see [below for nested schema](#nestedatt--fields))
- `justification_visibility` (String) Controls whether the justification field is shown or hidden on the request form. possible known values include one of ["JUSTIFICATION_VISIBILITY_UNSPECIFIED", "JUSTIFICATION_VISIBILITY_SHOW", "JUSTIFICATION_VISIBILITY_HIDE"]
- `name` (String) The human-readable name for the request schema.

### Read-Only

- `created_at` (String)
- `id` (String) The unique identifier of this request schema.

<a id="nestedatt--field_groups"></a>
### Nested Schema for `field_groups`

Optional:

- `default` (Boolean) The default field.
- `display_name` (String) The displayName field.
- `fields` (List of String) The fields field.
- `help_text` (String) The helpText field.
- `name` (String) The name field.


<a id="nestedatt--field_relationships"></a>
### Nested Schema for `field_relationships`

Optional:

- `at_least_one` (Attributes) The AtLeastOne message. (see [below for nested schema](#nestedatt--field_relationships--at_least_one))
- `dependent_on` (Attributes) DependentOn means the fields in field_names are only valid if every
 dependency is satisfied (see [below for nested schema](#nestedatt--field_relationships--dependent_on))
- `field_names` (List of String) The names of the fields that share this relationship
- `mutually_exclusive` (Attributes) The MutuallyExclusive message. (see [below for nested schema](#nestedatt--field_relationships--mutually_exclusive))
- `required_together` (Attributes) The RequiredTogether message. (see [below for nested schema](#nestedatt--field_relationships--required_together))

<a id="nestedatt--field_relationships--at_least_one"></a>
### Nested Schema for `field_relationships.at_least_one`


<a id="nestedatt--field_relationships--dependent_on"></a>
### Nested Schema for `field_relationships.dependent_on`

Optional:

- `dependencies` (Attributes List) The fields that must all be satisfied for the primary field_names to be valid (see [below for nested schema](#nestedatt--field_relationships--dependent_on--dependencies))
- `dependency_field_names` (List of String, Deprecated) Deprecated: use dependencies. Each name is read as a presence-only dependency.

<a id="nestedatt--field_relationships--dependent_on--dependencies"></a>
### Nested Schema for `field_relationships.dependent_on.dependencies`

Optional:

- `field_name` (String) The fieldName field.
- `values` (List of String) Empty means the field only needs to be filled



<a id="nestedatt--field_relationships--mutually_exclusive"></a>
### Nested Schema for `field_relationships.mutually_exclusive`


<a id="nestedatt--field_relationships--required_together"></a>
### Nested Schema for `field_relationships.required_together`



<a id="nestedatt--fields"></a>
### Nested Schema for `fields`

Optional:

- `admin_config` (Attributes) The AdminProviderConfig message. (see [below for nested schema](#nestedatt--fields--admin_config))
- `bool_field` (Attributes) The BoolField message.

This message contains a oneof named view. Only a single field of the following list may be set at a time:
  - checkboxField
  - toggleField (see [below for nested schema](#nestedatt--fields--bool_field))
- `description` (String) The description field.
- `display_name` (String) The displayName field.
- `file_field` (Attributes) The FileField message.

This message contains a oneof named view. Only a single field of the following list may be set at a time:
  - fileInputField (see [below for nested schema](#nestedatt--fields--file_field))
- `int64_field` (Attributes) The Int64Field message.

This message contains a oneof named view. Only a single field of the following list may be set at a time:
  - numberField (see [below for nested schema](#nestedatt--fields--int64_field))
- `name` (String) The name field.
- `oauth2_field` (Attributes) The Oauth2Field message.

This message contains a oneof named view. Only a single field of the following list may be set at a time:
  - oauth2FieldView (see [below for nested schema](#nestedatt--fields--oauth2_field))
- `read_only` (Boolean) When true, this field is displayed to the user but cannot be edited.
- `required` (Boolean) The required field.
- `shared_config` (Attributes) The SharedProviderConfig message. (see [below for nested schema](#nestedatt--fields--shared_config))
- `string_field` (Attributes) The StringField message.

This message contains a oneof named view. Only a single field of the following list may be set at a time:
  - textField
  - passwordField
  - selectField
  - pickerField
  - dateField
  - textFieldWithPresets (see [below for nested schema](#nestedatt--fields--string_field))
- `string_map_field` (Attributes) The StringMapField message. (see [below for nested schema](#nestedatt--fields--string_map_field))
- `user_config` (Attributes) The UserProviderConfig message. (see [below for nested schema](#nestedatt--fields--user_config))

<a id="nestedatt--fields--admin_config"></a>
### Nested Schema for `fields.admin_config`

Optional:

- `default_value_cel` (String) The defaultValueCel field.
- `show_to_user` (Boolean) The showToUser field.


<a id="nestedatt--fields--bool_field"></a>
### Nested Schema for `fields.bool_field`

Optional:

- `checkbox_field` (Attributes) The CheckboxField message. (see [below for nested schema](#nestedatt--fields--bool_field--checkbox_field))
- `default_value` (Boolean) The defaultValue field.
- `rules` (Attributes) BoolRules describes the constraints applied to `bool` values (see [below for nested schema](#nestedatt--fields--bool_field--rules))
- `toggle_field` (Attributes) The ToggleField message. (see [below for nested schema](#nestedatt--fields--bool_field--toggle_field))

<a id="nestedatt--fields--bool_field--checkbox_field"></a>
### Nested Schema for `fields.bool_field.checkbox_field`


<a id="nestedatt--fields--bool_field--rules"></a>
### Nested Schema for `fields.bool_field.rules`

Optional:

- `const` (Boolean) Const specifies that this field must be exactly the specified value


<a id="nestedatt--fields--bool_field--toggle_field"></a>
### Nested Schema for `fields.bool_field.toggle_field`



<a id="nestedatt--fields--file_field"></a>
### Nested Schema for `fields.file_field`

Optional:

- `accepted_file_types` (List of String) The acceptedFileTypes field.
- `file_input_field` (Attributes) The FileInputField message. (see [below for nested schema](#nestedatt--fields--file_field--file_input_field))
- `max_file_size` (String) The maxFileSize field.

<a id="nestedatt--fields--file_field--file_input_field"></a>
### Nested Schema for `fields.file_field.file_input_field`



<a id="nestedatt--fields--int64_field"></a>
### Nested Schema for `fields.int64_field`

Optional:

- `default_value` (String) The defaultValue field.
- `number_field` (Attributes) The NumberField message. (see [below for nested schema](#nestedatt--fields--int64_field--number_field))
- `placeholder` (String) The placeholder field.
- `rules` (Attributes) Int64Rules describes the constraints applied to `int64` values (see [below for nested schema](#nestedatt--fields--int64_field--rules))

<a id="nestedatt--fields--int64_field--number_field"></a>
### Nested Schema for `fields.int64_field.number_field`

Optional:

- `max_value` (String) The maxValue field.
- `min_value` (String) The minValue field.
- `step` (String) The step field.


<a id="nestedatt--fields--int64_field--rules"></a>
### Nested Schema for `fields.int64_field.rules`

Optional:

- `const` (String) Const specifies that this field must be exactly the specified value
- `gt` (String) Gt specifies that this field must be greater than the specified value,
 exclusive. If the value of Gt is larger than a specified Lt or Lte, the
 range is reversed.
- `gte` (String) Gte specifies that this field must be greater than or equal to the
 specified value, inclusive. If the value of Gte is larger than a
 specified Lt or Lte, the range is reversed.
- `ignore_empty` (Boolean) IgnoreEmpty specifies that the validation rules of this field should be
 evaluated only if the field is not empty
- `in` (List of String) In specifies that this field must be equal to one of the specified
 values
- `lt` (String) Lt specifies that this field must be less than the specified value,
 exclusive
- `lte` (String) Lte specifies that this field must be less than or equal to the
 specified value, inclusive
- `not_in` (List of String) NotIn specifies that this field cannot be equal to one of the specified
 values



<a id="nestedatt--fields--oauth2_field"></a>
### Nested Schema for `fields.oauth2_field`

Optional:

- `oauth2_field_view` (Attributes) The Oauth2FieldView message. (see [below for nested schema](#nestedatt--fields--oauth2_field--oauth2_field_view))

<a id="nestedatt--fields--oauth2_field--oauth2_field_view"></a>
### Nested Schema for `fields.oauth2_field.oauth2_field_view`



<a id="nestedatt--fields--shared_config"></a>
### Nested Schema for `fields.shared_config`

Optional:

- `default_value_cel` (String) The defaultValueCel field.
- `input_transformation_cel` (String) The inputTransformationCel field.
- `lock_default_values` (Boolean) The lockDefaultValues field.


<a id="nestedatt--fields--string_field"></a>
### Nested Schema for `fields.string_field`

Optional:

- `date_field` (Attributes) DateField renders a date picker. The value is an ISO-8601 calendar date
 ("YYYY-MM-DD") stored in the enclosing StringField's string value. (see [below for nested schema](#nestedatt--fields--string_field--date_field))
- `default_value` (String) The defaultValue field.
- `password_field` (Attributes) The PasswordField message. (see [below for nested schema](#nestedatt--fields--string_field--password_field))
- `picker_field` (Attributes) The PickerField message.

This message contains a oneof named type. Only a single field of the following list may be set at a time:
  - appUserPicker
  - resourcePicker
  - c1UserPicker (see [below for nested schema](#nestedatt--fields--string_field--picker_field))
- `placeholder` (String) The placeholder field.
- `regex_error_message` (String) Shown when the value does not match rules.pattern. Empty uses the default message.
- `rules` (Attributes) StringRules describe the constraints applied to `string` values

This message contains a oneof named well_known. Only a single field of the following list may be set at a time:
  - email
  - hostname
  - ip
  - ipv4
  - ipv6
  - uri
  - uriRef
  - address
  - uuid
  - wellKnownRegex (see [below for nested schema](#nestedatt--fields--string_field--rules))
- `select_field` (Attributes) The SelectField message. (see [below for nested schema](#nestedatt--fields--string_field--select_field))
- `text_field` (Attributes) The TextField message. (see [below for nested schema](#nestedatt--fields--string_field--text_field))
- `text_field_with_presets` (Attributes) TextFieldWithPresets renders a free-text input alongside a list of presets
 that you define. Picking a preset fills the input, and the user can still
 edit the text before submitting. (see [below for nested schema](#nestedatt--fields--string_field--text_field_with_presets))

<a id="nestedatt--fields--string_field--date_field"></a>
### Nested Schema for `fields.string_field.date_field`

Optional:

- `default_to_today` (Boolean) Default the field to the render date when the StringField has no default_value.
- `max_date` (String) Latest selectable date, inclusive, as "YYYY-MM-DD". Empty means unbounded.
- `max_days_from_today` (Number) Latest selectable date expressed as an offset in days from the date the
 form is rendered; negative is in the past. Set this to 365 to cap a date at
 one year out. When both are set, the earlier of this and max_date applies.
 Enforcement is one day slack in each direction: the picker anchors today at
 the submitter's local midnight and the server anchors in UTC, so 365 admits
 366 days rather than reject a date the picker itself offered.
- `min_date` (String) Earliest selectable date, inclusive, as "YYYY-MM-DD". Empty means unbounded.
- `min_days_from_today` (Number) Earliest selectable date expressed as an offset in days from the date the
 form is rendered; negative is in the past. Prefer this over min_date for a
 rolling window, which would otherwise go stale. When both are set, the
 later of the two applies.


<a id="nestedatt--fields--string_field--password_field"></a>
### Nested Schema for `fields.string_field.password_field`

Optional:

- `multiline` (Boolean) Render the masked input as a multiline textarea, for secrets that span
 lines such as a PEM-encoded key.


<a id="nestedatt--fields--string_field--picker_field"></a>
### Nested Schema for `fields.string_field.picker_field`

Optional:

- `app_user_picker` (Attributes) The AppUserFilter message. (see [below for nested schema](#nestedatt--fields--string_field--picker_field--app_user_picker))
- `c1_user_picker` (Attributes) C1UserFilter is used to configure a picker for selecting ConductorOne users.
 This is distinct from AppUserFilter which selects accounts within a connected app. (see [below for nested schema](#nestedatt--fields--string_field--picker_field--c1_user_picker))
- `resource_picker` (Attributes) The AppResourceFilter message. (see [below for nested schema](#nestedatt--fields--string_field--picker_field--resource_picker))

<a id="nestedatt--fields--string_field--picker_field--app_user_picker"></a>
### Nested Schema for `fields.string_field.picker_field.app_user_picker`

Optional:

- `app_id` (String) The appId field.


<a id="nestedatt--fields--string_field--picker_field--c1_user_picker"></a>
### Nested Schema for `fields.string_field.picker_field.c1_user_picker`

Optional:

- `exclude_user_ids` (List of String) Remove these users from the selectable set, after user_ids is applied.
- `include_deactivated` (Boolean) Make deactivated and deleted users selectable. Defaults to enabled-only.
- `user_ids` (List of String) Restrict the selectable set to these users. Empty means every user is selectable.
 Capped at the number of refs SearchUsers accepts in one request.


<a id="nestedatt--fields--string_field--picker_field--resource_picker"></a>
### Nested Schema for `fields.string_field.picker_field.resource_picker`

Optional:

- `app_id` (String) The appId field.
- `resource_type_id` (String) The resourceTypeId field.



<a id="nestedatt--fields--string_field--rules"></a>
### Nested Schema for `fields.string_field.rules`

Optional:

- `address` (Boolean) Address specifies that the field must be either a valid hostname as
 defined by RFC 1034 (which does not support internationalized domain
 names or IDNs), or it can be a valid IP (v4 or v6).
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `const` (String) Const specifies that this field must be exactly the specified value
- `contains` (String) Contains specifies that this field must have the specified substring
 anywhere in the string.
- `email` (Boolean) Email specifies that the field must be a valid email address as
 defined by RFC 5322
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `hostname` (Boolean) Hostname specifies that the field must be a valid hostname as
 defined by RFC 1034. This constraint does not support
 internationalized domain names (IDNs).
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `ignore_empty` (Boolean) IgnoreEmpty specifies that the validation rules of this field should be
 evaluated only if the field is not empty
- `in` (List of String) In specifies that this field must be equal to one of the specified
 values
- `ip` (Boolean) Ip specifies that the field must be a valid IP (v4 or v6) address.
 Valid IPv6 addresses should not include surrounding square brackets.
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `ipv4` (Boolean) Ipv4 specifies that the field must be a valid IPv4 address.
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `ipv6` (Boolean) Ipv6 specifies that the field must be a valid IPv6 address. Valid
 IPv6 addresses should not include surrounding square brackets.
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `len_bytes` (String) LenBytes specifies that this field must be the specified number of bytes
 at a minimum
- `length` (String) Len specifies that this field must be the specified number of
 characters (Unicode code points). Note that the number of
 characters may differ from the number of bytes in the string.
- `max_bytes` (String) MaxBytes specifies that this field must be the specified number of bytes
 at a maximum
- `max_len` (String) MaxLen specifies that this field must be the specified number of
 characters (Unicode code points) at a maximum. Note that the number of
 characters may differ from the number of bytes in the string.
- `min_bytes` (String) MinBytes specifies that this field must be the specified number of bytes
 at a minimum
- `min_len` (String) MinLen specifies that this field must be the specified number of
 characters (Unicode code points) at a minimum. Note that the number of
 characters may differ from the number of bytes in the string.
- `not_contains` (String) NotContains specifies that this field cannot have the specified substring
 anywhere in the string.
- `not_in` (List of String) NotIn specifies that this field cannot be equal to one of the specified
 values
- `pattern` (String) Pattern specifes that this field must match against the specified
 regular expression (RE2 syntax). The included expression should elide
 any delimiters.
- `prefix` (String) Prefix specifies that this field must have the specified substring at
 the beginning of the string.
- `strict` (Boolean) This applies to regexes HTTP_HEADER_NAME and HTTP_HEADER_VALUE to enable
 strict header validation.
 By default, this is true, and HTTP header validations are RFC-compliant.
 Setting to false will enable a looser validations that only disallows
 \r\n\0 characters, which can be used to bypass header matching rules.
- `suffix` (String) Suffix specifies that this field must have the specified substring at
 the end of the string.
- `uri` (Boolean) Uri specifies that the field must be a valid, absolute URI as defined
 by RFC 3986
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `uri_ref` (Boolean) UriRef specifies that the field must be a valid URI as defined by RFC
 3986 and may be relative or absolute.
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `uuid` (Boolean) Uuid specifies that the field must be a valid UUID as defined by
 RFC 4122
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
- `well_known_regex` (String) WellKnownRegex specifies a common well known pattern defined as a regex.
This field is part of the `well_known` oneof.
See the documentation for `validate.StringRules` for more details.
possible known values include one of ["UNKNOWN", "HTTP_HEADER_NAME", "HTTP_HEADER_VALUE"]


<a id="nestedatt--fields--string_field--select_field"></a>
### Nested Schema for `fields.string_field.select_field`

Optional:

- `options` (Attributes List) The options field. (see [below for nested schema](#nestedatt--fields--string_field--select_field--options))
- `type` (String) The type field. possible known values include one of ["SELECT_TYPE_UNSPECIFIED", "SELECT_TYPE_DROPDOWN", "SELECT_TYPE_RADIO", "SELECT_TYPE_BUTTONS"]

<a id="nestedatt--fields--string_field--select_field--options"></a>
### Nested Schema for `fields.string_field.select_field.options`

Optional:

- `description` (String) Used for type BUTTONS
- `display_name` (String) The displayName field.
- `value` (String) The value field.



<a id="nestedatt--fields--string_field--text_field"></a>
### Nested Schema for `fields.string_field.text_field`

Optional:

- `multiline` (Boolean) The multiline field.
- `suffix` (String) Static text displayed as an end adornment (e.g. ".example.com" for domain fields).


<a id="nestedatt--fields--string_field--text_field_with_presets"></a>
### Nested Schema for `fields.string_field.text_field_with_presets`

Optional:

- `multiline` (Boolean) Render the input as a multiline textarea.
- `presets` (Attributes List) The presets offered to the user, in display order. (see [below for nested schema](#nestedatt--fields--string_field--text_field_with_presets--presets))

<a id="nestedatt--fields--string_field--text_field_with_presets--presets"></a>
### Nested Schema for `fields.string_field.text_field_with_presets.presets`

Optional:

- `display_name` (String) Optional label for the preset. Clients that don't support labels show the value.
- `value` (String) Text written into the field when the preset is picked.




<a id="nestedatt--fields--string_map_field"></a>
### Nested Schema for `fields.string_map_field`

Optional:

- `default_value` (Map of String) The defaultValue field.
- `rules` (Attributes) The StringMapRules message. (see [below for nested schema](#nestedatt--fields--string_map_field--rules))
- `secret` (Boolean) If secret, the map's values are write-only and rendered masked. Keys stay
 readable.

<a id="nestedatt--fields--string_map_field--rules"></a>
### Nested Schema for `fields.string_map_field.rules`

Optional:

- `is_required` (Boolean) The isRequired field.
- `validate_empty` (Boolean) The validateEmpty field.



<a id="nestedatt--fields--user_config"></a>
### Nested Schema for `fields.user_config`

Optional:

- `input_transformation_cel` (String) The inputTransformationCel field.

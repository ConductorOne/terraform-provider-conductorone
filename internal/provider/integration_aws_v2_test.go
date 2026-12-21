package provider

import (
	"context"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// awsV2AcceptedConfigNames are the config names the AWS v2 connector accepts:
// C1 names that ConductorOne maps to baton-aws fields, and baton-aws field
// names. Any other name is rejected on create and update with
// "unexpected field name ... in config for schema: AWS".
var awsV2AcceptedConfigNames = []string{
	"aws_external_id",
	"aws_iam_assume_role_name",
	"aws_orgs_enable",
	"aws_role_arn",
	"aws_sso_enable",
	"aws_sso_region",
	"aws_sync_secrets",
	"create-account-resource-type",
	"global-aws-cross-account-iam-enabled",
	"sync-iam-user-console-access",
	"sync-only-attached-policies",
	"sync-resource-tags",
	"sync-sso-user-last-login",
}

func TestAwsV2Schema(t *testing.T) {
	resp := &resource.SchemaResponse{}
	r, ok := NewIntegrationAwsV2Resource().(*IntegrationAwsV2Resource)
	if !ok {
		t.Fatal("NewIntegrationAwsV2Resource did not return an *IntegrationAwsV2Resource")
	}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", resp.Diagnostics)
	}
	for _, name := range []string{"aws_sso_scim_enable", "aws_sso_scim_endpoint", "aws_sso_scim_access_token"} {
		if _, ok := resp.Schema.Attributes[name]; ok {
			t.Errorf("schema has %q, which the AWS v2 connector rejects", name)
		}
	}
	for _, name := range []string{
		"aws_iam_assume_role_name",
		"create_account_resource_type",
		"global_aws_cross_account_iam_enabled",
		"sync_iam_user_console_access",
		"sync_only_attached_policies",
		"sync_resource_tags",
		"sync_sso_user_last_login",
	} {
		if _, ok := resp.Schema.Attributes[name]; !ok {
			t.Errorf("schema is missing %q", name)
		}
	}
}

func TestAwsV2PopulateConfigSendsOnlyAcceptedNames(t *testing.T) {
	model := &IntegrationAwsV2ResourceModel{
		AwsExternalId:        types.StringValue("external-id"),
		AwsRoleArn:           types.StringValue("arn:aws:iam::123456789012:role/c1"),
		AwsOrgsEnable:        types.BoolValue(true),
		AwsSsoEnable:         types.BoolValue(true),
		AwsSsoRegion:         types.StringValue("us-east-2"),
		AwsSyncSecrets:       types.BoolValue(false),
		AwsIamAssumeRoleName: types.StringValue("OrganizationAccountAccessRole"),

		GlobalAwsCrossAccountIamEnabled: types.BoolValue(true),
		SyncSsoUserLastLogin:            types.BoolValue(true),
		SyncIamUserConsoleAccess:        types.BoolValue(true),
		SyncOnlyAttachedPolicies:        types.BoolValue(true),
		SyncResourceTags:                types.BoolValue(true),
		CreateAccountResourceType:       types.StringValue("sso_user"),
	}

	got := make([]string, 0)
	for name := range model.populateConfig() {
		got = append(got, name)
	}
	sort.Strings(got)

	// aws_external_id is computed by ConductorOne and never sent.
	want := []string{
		"aws_iam_assume_role_name",
		"aws_orgs_enable",
		"aws_role_arn",
		"aws_sso_enable",
		"aws_sso_region",
		"aws_sync_secrets",
		"create-account-resource-type",
		"global-aws-cross-account-iam-enabled",
		"sync-iam-user-console-access",
		"sync-only-attached-policies",
		"sync-resource-tags",
		"sync-sso-user-last-login",
	}
	if len(got) != len(want) {
		t.Fatalf("populateConfig sent %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("populateConfig sent %v, want %v", got, want)
		}
	}

	accepted := make(map[string]bool, len(awsV2AcceptedConfigNames))
	for _, name := range awsV2AcceptedConfigNames {
		accepted[name] = true
	}
	for _, name := range got {
		if !accepted[name] {
			t.Errorf("populateConfig sent %q, which the AWS v2 connector rejects", name)
		}
	}
}

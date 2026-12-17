package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
)

func TestPreserveManualAssigneeStyle(t *testing.T) {
	const before = `{"provisionSteps":[{"manual":{"instructions":"initial","userIds":["u1","u2"]}},{"manual":{"instructions":"second"}}]}`
	const defaulted = `{"provisionSteps":[{"manual":{"assignee":null,"instructions":"initial","userIds":["u1","u2"]}},{"manual":{"assignee":null,"instructions":"second"}}]}`
	cases := []struct {
		name    string
		prior   string
		current string
		want    string
	}{
		{"omitted assignee", before, defaulted, before},
		{"configured null assignee", defaulted, before, defaulted},
		{"assignee object added", before, strings.Replace(defaulted, "null", `{"users":{"userIds":["u3"]}}`, 1), ""},
		{"instructions changed", before, strings.Replace(defaulted, "initial", "edited", 1), ""},
		{"user IDs reordered", before, strings.Replace(defaulted, `"u1","u2"`, `"u2","u1"`, 1), ""},
		{"other null added", before, strings.Replace(defaulted, `"assignee":null`, `"assignee":null,"extra":null`, 1), ""},
		{"large number changed", strings.Replace(before, `"initial"`, "9007199254740992", 1), strings.Replace(defaulted, `"initial"`, "9007199254740993", 1), ""},
		{"trailing value", before, defaulted + "{}", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.want
			if want == "" {
				want = tc.current
			}
			got := preserveManualAssigneeStyle(jsontypes.NewNormalizedValue(tc.prior), jsontypes.NewNormalizedValue(tc.current))
			if got.ValueString() != want {
				t.Errorf("got %s, want %s", got.ValueString(), want)
			}
		})
	}
}

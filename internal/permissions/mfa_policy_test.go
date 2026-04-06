package permissions

import "testing"

func TestMemberMFARequirement(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		role          string
		mode          string
		requiredRoles []string
		override      string
		wantRequired  bool
		wantSource    string
	}{
		{name: "optional", role: "editor", mode: "optional", wantRequired: false, wantSource: ""},
		{name: "all members", role: "viewer", mode: "all_members", wantRequired: true, wantSource: "all members"},
		{name: "admins and above", role: "admin", mode: "admins_and_above", wantRequired: true, wantSource: "admins and above"},
		{name: "selected role", role: "editor", mode: "selected_roles", requiredRoles: []string{"editor"}, wantRequired: true, wantSource: "role requirement"},
		{name: "required override", role: "viewer", mode: "optional", override: "required", wantRequired: true, wantSource: "user override"},
		{name: "not required override", role: "editor", mode: "all_members", override: "not_required", wantRequired: false, wantSource: ""},
		{name: "owner exemption ignored", role: "owner", mode: "all_members", override: "not_required", wantRequired: true, wantSource: "all members"},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			gotRequired, gotSource := memberMFARequirement(test.role, test.mode, test.requiredRoles, test.override)
			if gotRequired != test.wantRequired || gotSource != test.wantSource {
				t.Fatalf("memberMFARequirement() = (%v, %q), want (%v, %q)", gotRequired, gotSource, test.wantRequired, test.wantSource)
			}
		})
	}
}

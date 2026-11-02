package portal

import "testing"

func TestPortalRoleContextOnlySelectsGrantedSupportedRole(t *testing.T) {
	roles := []portalRole{{Role: "snsu_mrb_director", Profile: "mrb"}, {Role: "lab_head", Profile: "lab"}, {Role: "akip_operator", Profile: "akip"}}
	for _, tc := range []struct{ requested, want string }{
		{"", "snsu_mrb_director"}, {"lab_head", "lab_head"}, {"akip_operator", "akip_operator"},
		{"snsu_deputy", "snsu_mrb_director"}, {"administrator", "snsu_mrb_director"}, {"expired_role", "snsu_mrb_director"},
	} {
		if got := selectedPortalRole(roles, tc.requested); got.Role != tc.want {
			t.Fatalf("requested %q selected %q, want %q", tc.requested, got.Role, tc.want)
		}
	}
	if got := selectedPortalRole(nil, "snsu_deputy"); got.Role != "" || got.Profile != "" {
		t.Fatal("empty grants must not create a context")
	}
}

func TestPortalRoleProfilesPreserveOperationalBoundaries(t *testing.T) {
	if portalProfile("up_pic") != "up" {
		t.Fatal("UP PIC must not receive a Sistu or director profile")
	}
	for _, role := range []string{"lab_executor", "lab_supervisor", "lab_head", "lab_staff"} {
		if portalProfile(role) != "lab" {
			t.Fatalf("%s must remain lab scoped", role)
		}
	}
	for _, role := range []string{"akip_operator", "akip_reviewer"} {
		if portalProfile(role) != "akip" {
			t.Fatalf("%s must use the AKIP workspace", role)
		}
	}
	if portalProfile("administrator") != "" || portalProfile("unknown") != "" {
		t.Fatal("historical and unknown roles must not inherit new access")
	}
}

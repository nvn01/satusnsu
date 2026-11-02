package portal

import (
	"net/url"
	"testing"
)

func TestExecutiveScopeCannotBeExpandedByQuery(t *testing.T) {
	for _, tc := range []struct {
		profile, query, scope string
		status                int
	}{
		{"mrb", "", "SNSU_MRB", 200}, {"tk", "", "SNSU_TK", 200}, {"deputy", "", "", 200},
		{"deputy", "directorate=tk&field=pr", "SNSU_TK", 200},
		{"deputy", "directorate=mrb&field=massa", "SNSU_MRB", 200},
		{"mrb", "directorate=tk", "", 403}, {"tk", "directorate=mrb", "", 403},
		{"tk", "field=massa", "", 403}, {"mrb", "division=suhu", "", 403},
		{"deputy", "directorate=tk&field=massa", "", 403},
		{"tk", "directorate=all", "", 400}, {"deputy", "field=unknown", "", 400},
		{"", "", "", 403},
		{"lab", "", "", 403}, {"lab", "field=massa", "", 403},
		{"up", "", "", 403}, {"up", "directorate=tk", "", 403},
		{"admin", "", "", 403}, {"admin", "directorate=mrb", "", 403},
	} {
		q, _ := url.ParseQuery(tc.query)
		scope, status, err := resolvePortalScope(tc.profile, q)
		if status != tc.status || (status == 200 && (scope != tc.scope || err != nil)) || (status != 200 && err == nil) {
			t.Fatalf("%s %s -> %s %d %v", tc.profile, tc.query, scope, status, err)
		}
	}
	for _, view := range []string{"mrb", "mrq"} {
		if !restrictedMRBSource("/api/table-view/export", url.Values{"view": {view}}) {
			t.Fatal("export bypass")
		}
	}
}

func TestDataAdminRequiresDedicatedRole(t *testing.T) {
	for _, role := range []string{"admin_data_manager", "admin_data_technical"} {
		if portalProfile(role) != "admin" {
			t.Fatalf("%s must use the isolated admin profile", role)
		}
	}
	if portalProfile("administrator") != "" {
		t.Fatal("historical administrator must not inherit new data permissions")
	}
}

func TestLaboratoryRolesUseOperationalPortalProfile(t *testing.T) {
	for _, role := range []string{"lab_staff", "lab_head"} {
		if portalProfile(role) != "lab" {
			t.Fatal("PIC must not inherit a directorate profile")
		}
	}
}

package portal

import "testing"

func TestSubscopeReportBillingCohortPrecedesDisplayScope(t *testing.T) {
	for _, v := range []struct {
		profile, display, want string
		denied                 bool
	}{
		{"deputy", "", "", false},
		{"deputy", "SNSU_MRB", "", false},
		{"deputy", "SNSU_TK", "", false},
		{"mrb", "SNSU_MRB", "SNSU_MRB", false},
		{"tk", "SNSU_TK", "SNSU_TK", false},
		{"mrb", "SNSU_TK", "", true},
		{"lab", "SNSU_MRB", "", true},
	} {
		got, err := subscopeReportBillingScope(v.profile, v.display)
		if (err != nil) != v.denied || got != v.want {
			t.Fatalf("%+v: scope=%q error=%v", v, got, err)
		}
	}
}

func TestCanonicalMRQAttributionUsesExplicitMapping(t *testing.T) {
	for _, v := range []struct{ group, detail, state, want string }{
		{"massa", "massa", "MAPPED", "Massa"},
		{"tekanan", "tekanan", "MAPPED", "Tekanan"},
		{"gaya-torsi", "torsi", "MAPPED", "Torsi"},
		{"gaya-torsi", "", "MAPPED", "Lainnya"},
		{"volume-densitas", "densitas", "MAPPED", "Densitas"},
		{"aliran", "aliran", "MAPPED", "Flow"},
		{"massa", "massa", "AMBIGUOUS", "Lainnya"},
	} {
		if got := mrqCanonicalLabel(v.group, v.detail, v.state); got != v.want {
			t.Fatalf("%+v got %s", v, got)
		}
	}
	values := map[string]string{"source-id-of-weight": "Massa", "source-id-of-pressure": "Tekanan"}
	if mrqCatalogueScope(values, "renamed-or-new-unmapped-id") != "Lainnya" {
		t.Fatal("an unmapped ID inherited another catalogue name")
	}
}

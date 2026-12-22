package portal

import (
	"encoding/json"
	"testing"
)

func TestDashboardPreferenceShape(t *testing.T) {
	for _, sample := range []struct {
		body string
		ok   bool
	}{
		{`{"revision":0,"panels":{}}`, true},
		{`{"revision":2,"panels":{"home.people":{"order":["education","gender"],"hidden":["gender"]},"view.services.customers":{"order":["Sumber layanan"],"hidden":[]}}}`, true},
		{`{"revision":-1,"panels":{}}`, false},
		{`{"revision":1,"panels":null}`, false},
		{`{"panels":{"home":{"order":["a","a"],"hidden":[]}}}`, false},
		{`{"panels":{"menu":{"order":[],"hidden":["a\n"]}}}`, false},
		{`{"panels":{"access":{"order":[],"hidden":[]}}}`, false},
		{`{"panels":{"home":{}}}`, false},
	} {
		var layout dashboardLayout
		if err := json.Unmarshal([]byte(sample.body), &layout); err != nil || validDashboard(layout) != sample.ok {
			t.Errorf("unexpected validation for %s (%v)", sample.body, err)
		}
	}
}

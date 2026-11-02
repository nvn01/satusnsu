package manualup

import (
	"errors"
	"net/http/httptest"
	"testing"
)

func TestUPInputBelongsToExplicitPICAndReviewStaysSeparate(t *testing.T) {
	for _, tc := range []struct {
		roles                          []string
		input, labReview, globalReview bool
		dirs                           int
	}{
		{[]string{"up_pic"}, true, false, false, 0},
		{[]string{"lab_staff", "lab_executor"}, false, false, false, 0},
		{[]string{"lab_supervisor", "lab_head"}, false, true, false, 0},
		{[]string{"akip_operator"}, false, false, false, 2},
		{[]string{"akip_reviewer"}, false, false, true, 2},
		{[]string{"snsu_mrb_director"}, false, false, false, 1},
		{[]string{"akip_reviewer", "up_pic"}, true, false, true, 2},
	} {
		p := upPermissions(tc.roles)
		if p.LabInput != tc.input || p.LabReview != tc.labReview || p.GlobalReview != tc.globalReview || len(p.Directorates) != tc.dirs {
			t.Fatalf("%v unexpected permissions: %+v", tc.roles, p)
		}
	}
	if isIndependentReview("actor", "actor") || isIndependentReview("", "author") || !isIndependentReview("reviewer", "author") {
		t.Fatal("UP reviews must use a separate current actor")
	}
}

func TestUPWritingCannotUseAnotherLaboratoryOrReadOnlyGrant(t *testing.T) {
	req := httptest.NewRequest("POST", "https://data.satusnsu.site/api/manual-up/records", nil)
	req.Header.Set("Origin", "https://data.satusnsu.site")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-SatuSNSU-Request", "manual-up")
	pic := actor{ID: "pic", Origin: "https://data.satusnsu.site", Laboratories: []Laboratory{{ID: "kimia", CanEdit: true}, {ID: "biologi", CanEdit: false}}}
	if err := pic.writing(req, "kimia", false); err != nil {
		t.Fatalf("own laboratory input rejected: %v", err)
	}
	for _, tc := range []struct {
		lab    string
		review bool
	}{{"biologi", false}, {"other", false}, {"kimia", true}} {
		var p problem
		if err := pic.writing(req, tc.lab, tc.review); !errors.As(err, &p) || p.status != 403 {
			t.Fatalf("ungranted action accepted: %+v %v", tc, err)
		}
	}
	req.Header.Set("Origin", "https://other.example")
	if err := pic.writing(req, "kimia", false); err == nil {
		t.Fatal("cross-origin write accepted")
	}
}

func TestOrdinaryLabReadersDoNotReceiveUPInputOrReview(t *testing.T) {
	p := upPermissions([]string{"lab_staff", "lab_executor"})
	if !p.LabRead || p.LabInput || p.LabReview || p.GlobalReview || len(p.Directorates) != 0 {
		t.Fatalf("lab read boundary changed: %+v", p)
	}
	p = upPermissions([]string{"snsu_mrb_director", "up_pic"})
	if !p.LabRead || !p.LabInput || p.LabReview || p.GlobalReview || len(p.Directorates) != 1 || p.Directorates[0] != "SNSU_MRB" {
		t.Fatalf("mixed roles lost explicit input or reporting scope: %+v", p)
	}
}

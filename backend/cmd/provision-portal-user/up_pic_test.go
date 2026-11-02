package main

import "testing"

func TestUPProvisioningRequiresExactReviewedIdentityAndLaboratory(t *testing.T) {
	for _, tc := range []struct {
		username, lab, name string
		valid               bool
	}{
		{"00700", "SNSU-KIMIA", "PIC UP Kimia (sementara)", true},
		{"00800", "SNSU-BIOLOGI", "PIC UP Biologi (sementara)", true},
		{"00700", "SNSU-BIOLOGI", "", false}, {"00800", "SNSU-KIMIA", "", false},
		{"00700", "", "", false}, {"00800", "SNSU-MASSA", "", false}, {"00600", "SNSU-KIMIA", "", false},
	} {
		identity, err := reviewedUPIdentity(tc.username, tc.lab)
		if (err == nil) != tc.valid {
			t.Fatalf("unexpected mapping acceptance: %s %s", tc.username, tc.lab)
		}
		if tc.valid && (identity.Username != tc.username || identity.Laboratory != tc.lab || identity.Name != tc.name) {
			t.Fatalf("wrong UP mapping: %+v", identity)
		}
	}
}

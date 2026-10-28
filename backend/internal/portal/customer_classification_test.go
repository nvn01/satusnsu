package portal

import "testing"

func TestExternalCustomerRankingRequiresExplicitClassification(t *testing.T) {
	for _, item := range []struct {
		relation, order string
		want            bool
	}{
		{"E", "I-26-1", true},
		{"IL", "E-26-1", false},
		{"AL", "E-26-1", false},
		{"", "E-26-1", false},
		{"", "2025", false},
		{"UNKNOWN", "E-26-1", false},
	} {
		if got := externalCertificateCustomer(item.relation); got != item.want {
			t.Errorf("relation=%q order=%q external=%v want=%v", item.relation, item.order, got, item.want)
		}
	}
	for _, item := range []struct {
		order string
		want  bool
	}{{"E-26-1", true}, {" i-26-1 ", false}, {"", false}, {"EXT-1", false}, {"2025", false}} {
		if got := externalOrderCustomer(item.order); got != item.want {
			t.Errorf("source order %q external=%v want=%v", item.order, got, item.want)
		}
	}
}

func TestPaidCustomerRankingRequiresOneUnambiguousExternalAttribution(t *testing.T) {
	rows := []struct {
		key, customer, order string
		amount               int64
	}{
		{"single", "Unit A", "E-1", 100}, {"single", " Unit A ", "E-1", 100},
		{"mixed", "Unit B", "E-2", 200}, {"mixed", "Internal", "I-2", 200},
		{"names", "Unit C", "E-3", 300}, {"names", "Unit D", "E-4", 300},
		{"amount", "Unit E", "E-5", 400}, {"amount", "Unit E", "E-5", 500},
		{"internal", "Internal", "I-6", 600}, {"unknown", "Unit F", "2025", 700},
		{"missing", "-", "E-7", 800},
	}
	attributions := map[string]mrqBillingAttribution{}
	for _, row := range rows {
		observeBillingCustomer(attributions, row.key, row.customer, row.order, row.amount)
	}
	customers, coverage := summarizeBillingCustomers(attributions)
	if len(customers) != 1 || customers["Unit A"] != 100 {
		t.Fatalf("invoice was duplicated or attributed arbitrarily: %+v", customers)
	}
	if coverage.EligibleBills != 1 || coverage.AmbiguousBills != 3 || coverage.OtherExcludedBills != 3 {
		t.Fatalf("excluded attribution coverage hidden: %+v", coverage)
	}
	if !attributions["single"].Eligible || attributions["mixed"].Eligible || attributions["names"].Eligible || attributions["amount"].Eligible {
		t.Fatal("records and ranking eligibility differ")
	}
}

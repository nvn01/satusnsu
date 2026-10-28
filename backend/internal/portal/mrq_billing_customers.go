package portal

import (
	"context"
	"strings"
)

type mrqBillingAttribution struct {
	Customer, Classification string
	Amount                   int64
	Eligible, Ambiguous      bool
}
type mrqPaidCustomerCoverage struct {
	EligibleBills      int `json:"eligibleBills"`
	AmbiguousBills     int `json:"ambiguousBills"`
	OtherExcludedBills int `json:"otherExcludedBills"`
}

func rankingCustomer(value string) string {
	value = strings.TrimSpace(value)
	if value == "-" || value == "–" {
		return ""
	}
	return value
}

func observeBillingCustomer(values map[string]mrqBillingAttribution, key, customer, order string, amount int64) {
	customer, classification := rankingCustomer(customer), tableOrderKind(order)
	next := mrqBillingAttribution{Customer: customer, Classification: classification, Amount: amount, Eligible: customer != "" && externalOrderCustomer(order)}
	if previous, exists := values[key]; exists {
		next.Ambiguous = previous.Ambiguous || previous.Customer != next.Customer || previous.Classification != next.Classification || previous.Amount != next.Amount
		next.Eligible = previous.Eligible && next.Eligible && !next.Ambiguous
	}
	values[key] = next
}

func summarizeBillingCustomers(values map[string]mrqBillingAttribution) (map[string]int64, mrqPaidCustomerCoverage) {
	customers, coverage := map[string]int64{}, mrqPaidCustomerCoverage{}
	for _, value := range values {
		switch {
		case value.Eligible:
			customers[value.Customer] += value.Amount
			coverage.EligibleBills++
		case value.Ambiguous:
			coverage.AmbiguousBills++
		default:
			coverage.OtherExcludedBills++
		}
	}
	return customers, coverage
}

func (api *spartaAPI) mrqBillingCustomerAttributions(ctx context.Context, start, end string) (map[string]mrqBillingAttribution, error) {
	rows, err := api.db.Query(ctx, `SELECT a.id_sumber,COALESCE(a.kode_tagihan,''),a.jumlah_rupiah,COALESCE(p.nama_pemilik,''),COALESCE(p.nomor_pesanan,'') FROM sparta_aktivitas_aktif a JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id WHERE a.jenis='tagihan' AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber AND p.bidang_sumber='massa' AND a.tanggal_bayar >= $1::date AND a.tanggal_bayar < $2::date AND a.jumlah_rupiah IS NOT NULL AND a.jumlah_rupiah > 0`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := map[string]mrqBillingAttribution{}
	for rows.Next() {
		var id, code, customer, order string
		var amount int64
		if err = rows.Scan(&id, &code, &amount, &customer, &order); err != nil {
			return nil, err
		}
		if code == "" {
			code = "row:" + id
		}
		observeBillingCustomer(values, code, customer, order, amount)
	}
	return values, rows.Err()
}

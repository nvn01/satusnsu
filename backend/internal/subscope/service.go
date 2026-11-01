package subscope

import "context"

// LoadServiceResolver uses the same ID-based service attribution as Load.
// It resolves service request/certificate identities only; operational document/personnel IDs are
// never fetched. Callers must pass their already authorized laboratory scope.
func LoadServiceResolver(ctx context.Context, db Querier, ids []string, selected, measurement string) (*Resolver, error) {
	r := &Resolver{Selection: Selection{Subscope: selected, Measurement: measurement}, allowed: map[string]map[string]bool{}}
	if selected == "" && measurement == "" {
		return r, nil
	}
	opts, err := Options(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	if err = ValidateSelection(opts, r.Selection); err != nil {
		return nil, err
	}
	items, err := rows[struct {
		ID          string `json:"id"`
		Certificate string `json:"certificate"`
	}](ctx, db, `SELECT DISTINCT jsonb_build_object('id',f.id,'certificate',COALESCE(f.certificate_no,'')) FROM subscope_service_facts f LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id WHERE f.lab=ANY($1::uuid[]) AND (s.kode=$2 OR $2='unmapped' AND f.subscope_id IS NULL) AND ($3='' OR d.kode=$3)`, ids, selected, measurement)
	if err != nil {
		return nil, err
	}
	r.allowed["REQUEST"] = map[string]bool{}
	r.allowed["CERTIFICATE"] = map[string]bool{}
	for _, item := range items {
		r.allowed["REQUEST"][item.ID] = true
		if item.Certificate != "" {
			r.allowed["CERTIFICATE"][item.Certificate] = true
		}
	}
	return r, nil
}

// ServiceCertificates returns only the service-certificate numbers selected by
// this resolver. It never includes operational identities or other source kinds.
func (r *Resolver) ServiceCertificates() []string {
	out := []string{}
	if r != nil {
		for number := range r.allowed["CERTIFICATE"] {
			out = append(out, number)
		}
	}
	return out
}

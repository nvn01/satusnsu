package subscope

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

func rows[T any](ctx context.Context, db Querier, sql string, args ...any) ([]T, error) {
	r, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	out := []T{}
	for r.Next() {
		var raw []byte
		if err = r.Scan(&raw); err != nil {
			return nil, err
		}
		var v T
		if err = json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, r.Err()
}

func Options(ctx context.Context, db Querier, ids []string) ([]Option, error) {
	return rows[Option](ctx, db, `SELECT jsonb_build_object('laboratoryId',s.laboratorium_id,'code',s.kode,'name',s.nama,'measurements',COALESCE((SELECT jsonb_agg(jsonb_build_object('code',d.kode,'name',d.nama) ORDER BY d.urutan,d.kode) FROM jenis_pengukuran_sublingkup d WHERE d.sub_lingkup_id=s.id),'[]'::jsonb)) FROM sub_lingkup_laboratorium s WHERE s.laboratorium_id=ANY($1::uuid[]) AND s.aktif ORDER BY s.laboratorium_id,s.urutan,s.kode`, ids)
}

func LoadResolver(ctx context.Context, db Querier, ids []string, selected, measurement string) (*Resolver, error) {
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
	// Operational lists can explicitly request archived records. Resolve their
	// identities too; aggregate counts continue using active-only record facts.
	items, err := rows[struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	}](ctx, db, `WITH identities AS(
 SELECT laboratorium_id lab,'ASSET'::text kind,id,lingkup_penggunaan fields FROM alat_laboratorium
 UNION ALL SELECT laboratorium_id,'PERSONNEL',id,lingkup FROM personel_laboratorium
 UNION ALL SELECT laboratorium_id,'DOCUMENT',id,lingkup_penggunaan FROM dokumen_laboratorium
 UNION ALL SELECT laboratorium_id,'ENVIRONMENT',id,ARRAY[]::text[] FROM seri_lingkungan
 UNION ALL SELECT r.laboratorium_id,'CAPABILITY',r.id,COALESCE(v.lingkup,ARRAY[]::text[]) FROM rekaman_kapabilitas r LEFT JOIN LATERAL(SELECT lingkup FROM versi_kapabilitas WHERE rekaman_id=r.id ORDER BY urutan DESC LIMIT 1) v ON true
 UNION ALL SELECT laboratorium_id,'CMC',id,ARRAY[]::text[] FROM kemampuan_cmc
 UNION ALL SELECT w.laboratorium_id,'WORK',w.id,CASE WHEN jsonb_typeof(v.rekaman->'fields')='array' THEN ARRAY(SELECT jsonb_array_elements_text(v.rekaman->'fields')) ELSE ARRAY[]::text[] END FROM pekerjaan_sistu w LEFT JOIN LATERAL(SELECT rekaman FROM versi_pekerjaan_sistu WHERE pekerjaan_id=w.id ORDER BY urutan DESC LIMIT 1) v ON true
 ) SELECT DISTINCT jsonb_build_object('kind',i.kind,'id',i.id) FROM identities i CROSS JOIN LATERAL subscope_assignments(i.lab,i.kind,i.id,i.fields) f LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id WHERE i.lab=ANY($1::uuid[]) AND (s.kode=$2 OR $2='unmapped' AND f.subscope_id IS NULL) AND ($3='' OR d.kode=$3)`, ids, selected, measurement)
	if err != nil {
		return nil, err
	}
	for _, v := range items {
		k := recordKind(v.Kind)
		if r.allowed[k] == nil {
			r.allowed[k] = map[string]bool{}
		}
		r.allowed[k][v.ID] = true
	}
	return r, nil
}

const recordPeriod = `(f.kind IN ('ASSET','PERSONNEL','DOCUMENT','METHOD') OR cardinality($2::int[])=0 OR f.source_year=ANY($2::int[]))`
const selectedRecord = `($3='' OR s.kode=$3 OR $3='unmapped' AND f.subscope_id IS NULL) AND ($4='' OR d.kode=$4)`
const selectedService = `($3='' OR s.kode=$3 OR $3='unmapped' AND f.subscope_id IS NULL) AND ($4='' OR d.kode=$4)`

// All queries expose aggregates only. Source identities/titles/evidence never
// enter Summary, including for directors using this same read model.
func Load(ctx context.Context, db Querier, ids []string, years []int, selected, measurement string, billingLabIDs ...[]string) (Summary, error) {
	out := Empty()
	out.Selected = Selection{Subscope: selected, Measurement: measurement}
	out.SelectedYears = years
	var err error
	out.Options, err = Options(ctx, db, ids)
	if err != nil {
		return out, err
	}
	if err = ValidateSelection(out.Options, out.Selected); err != nil {
		return out, err
	}
	var mappingFingerprint string
	err = db.QueryRow(ctx, `SELECT md5(COALESCE((SELECT string_agg(to_jsonb(s)::text,'' ORDER BY s.id) FROM sub_lingkup_laboratorium s WHERE s.laboratorium_id=ANY($1::uuid[])),'')||COALESCE((SELECT string_agg(to_jsonb(d)::text,'' ORDER BY d.id) FROM jenis_pengukuran_sublingkup d JOIN sub_lingkup_laboratorium s ON s.id=d.sub_lingkup_id WHERE s.laboratorium_id=ANY($1::uuid[])),'')||COALESCE((SELECT string_agg(id::text||':'||revisi::text,'' ORDER BY id) FROM riwayat_pemetaan_sublingkup WHERE laboratorium_id=ANY($1::uuid[])),''))`, ids).Scan(&mappingFingerprint)
	if err != nil {
		return out, err
	}
	out.MappingVersion += "." + mappingFingerprint[:12]
	out.Periods = Periods{ServiceBasis: "Permohonan: tanggal daftar; sertifikat: tanggal pengesahan; tagihan indikatif: tanggal bayar", RecordBasis: "Inventaris/personel/dokumen/metode: seluruh tahun; kegiatan dan klaim: tahun sumber", ObservedAt: time.Now().UTC().Format(time.RFC3339), TATBasis: "Selang kalender tanggal daftar hingga pengesahan sertifikat terpublikasi; pasangan tanggal valid saja; bukan SLA atau backlog"}
	out.Notes = []string{
		"Pemetaan sublingkup tidak mengubah status teknis, akreditasi, kompetensi atau kelayakan alat.",
		"Nol dukungan terpetakan berarti belum ada hubungan tercatat; bukan bukti fasilitas atau kemampuan tidak ada.",
		"Satu alat, metode, personel atau dokumen dapat mendukung beberapa sublingkup. Total cakupan menghitung identitas unik dan subtotal dapat tumpang tindih.",
		"Cakupan pemetaan mencakup seluruh sublingkup lab pada tahun pilihan; data stok tetap meliputi seluruh tahun sumber.",
		"Draf/usulan KAN bukan lingkup disahkan. Tagihan bertanggal bayar bersifat indikatif dan belum merupakan realisasi PNBP resmi.",
		"Median/P90 adalah selang tanggal daftar–pengesahan pada sertifikat dengan tanggal valid, bukan ukuran waktu aktif pengukuran. Permohonan masuk dan sertifikat terbit merupakan kohort tanggal berbeda.",
	}
	base, err := rows[Row](ctx, db, `SELECT jsonb_build_object('laboratoryId',s.laboratorium_id,'laboratoryName',l.nama,'code',s.kode,'name',s.nama,'unassigned',false) FROM sub_lingkup_laboratorium s JOIN laboratorium l ON l.id=s.laboratorium_id WHERE s.laboratorium_id=ANY($1::uuid[]) AND s.aktif AND ($2='' OR s.kode=$2) ORDER BY l.nama,s.urutan,s.kode`, ids, selected)
	if err != nil {
		return out, err
	}
	out.Rows = base
	records, err := rows[Row](ctx, db, `SELECT jsonb_build_object('laboratoryId',f.lab,'laboratoryName',l.nama,'code',COALESCE(s.kode,'unmapped'),'name',COALESCE(s.nama,'Belum terpetakan'),'unassigned',f.subscope_id IS NULL,
 'capabilities',jsonb_build_object(
 'scopes',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE'),'scopeDrafts',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND f.state='DRAFT'),
 'scopeProposals',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND v.tahap='PROPOSAL'),'scopeDecisions',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND v.tahap='DECISION'),
 'methods',count(DISTINCT f.id) FILTER(WHERE f.kind='METHOD'),'methodPrimary',count(DISTINCT f.id) FILTER(WHERE f.kind='METHOD' AND v.jenis_sumber_metode='PRIMARY'),'methodReference',count(DISTINCT f.id) FILTER(WHERE f.kind='METHOD' AND v.jenis_sumber_metode='REFERENCE'),
 'assurance',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSURANCE'),'assurancePass',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSURANCE' AND v.penilaian='REPORTED_PASS'),'assuranceFail',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSURANCE' AND v.penilaian='REPORTED_FAIL'),
 'withReferenceMethod',count(DISTINCT f.id) FILTER(WHERE f.kind='SCOPE' AND NULLIF(trim(v.metode_acuan),'') IS NOT NULL)),
 'support',jsonb_build_object('assets',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSET'),'assetsUnknownCondition',count(DISTINCT f.id) FILTER(WHERE f.kind='ASSET' AND a.status IS NULL),
 'personnel',count(DISTINCT f.id) FILTER(WHERE f.kind='PERSONNEL'),'documents',count(DISTINCT f.id) FILTER(WHERE f.kind='DOCUMENT'),'environmentSeries',count(DISTINCT f.id) FILTER(WHERE f.kind='ENVIRONMENT'),
 'cmc',count(DISTINCT f.id) FILTER(WHERE f.kind='CMC'),'quality',count(DISTINCT f.id) FILTER(WHERE f.kind IN ('IMPROVEMENT','CORRECTION')),'insitu',count(DISTINCT f.id) FILTER(WHERE f.kind='INSITU')))
 FROM subscope_record_facts f JOIN laboratorium l ON l.id=f.lab LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id
 LEFT JOIN LATERAL(SELECT tahap,jenis_sumber_metode,penilaian,metode_acuan FROM versi_kapabilitas WHERE rekaman_id=f.id ORDER BY urutan DESC LIMIT 1) v ON f.kind IN ('METHOD','ASSURANCE','SCOPE')
 LEFT JOIN alat_laboratorium a ON a.id=f.id AND f.kind='ASSET'
 WHERE f.lab=ANY($1::uuid[]) AND `+recordPeriod+` AND `+selectedRecord+`
 GROUP BY f.lab,l.nama,s.kode,s.nama,f.subscope_id ORDER BY l.nama,s.kode NULLS LAST`, ids, years, selected, measurement)
	if err != nil {
		return out, err
	}
	byKey := map[string]int{}
	for i, r := range out.Rows {
		byKey[r.LaboratoryID+"/"+r.Code] = i
	}
	merge := func(r Row) *Row {
		key := r.LaboratoryID + "/" + r.Code
		if i, ok := byKey[key]; ok {
			return &out.Rows[i]
		}
		out.Rows = append(out.Rows, r)
		byKey[key] = len(out.Rows) - 1
		return &out.Rows[len(out.Rows)-1]
	}
	for _, r := range records {
		row := merge(r)
		row.Capabilities = r.Capabilities
		row.Support = r.Support
	}
	services, err := rows[Row](ctx, db, `SELECT jsonb_build_object('laboratoryId',f.lab,'laboratoryName',l.nama,'code',COALESCE(s.kode,'unmapped'),'name',COALESCE(s.nama,'Belum terpetakan'),'unassigned',f.subscope_id IS NULL,
 'services',jsonb_build_object('requests',count(DISTINCT f.id) FILTER(WHERE f.registered_on IS NOT NULL AND (cardinality($2::int[])=0 OR extract(year FROM f.registered_on)::int=ANY($2::int[]))),
 'certificates',count(DISTINCT f.certificate_no) FILTER(WHERE f.authorized_on IS NOT NULL AND (cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2::int[]))),
 'datedCertificates',count(DISTINCT f.certificate_no) FILTER(WHERE f.authorized_on>=f.registered_on AND (cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2::int[]))),
 'medianDays',percentile_cont(0.5) WITHIN GROUP(ORDER BY f.authorized_on-f.registered_on) FILTER(WHERE f.certificate_no IS NOT NULL AND f.authorized_on>=f.registered_on AND (cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2::int[]))),
 'p90Days',percentile_cont(0.9) WITHIN GROUP(ORDER BY f.authorized_on-f.registered_on) FILTER(WHERE f.certificate_no IS NOT NULL AND f.authorized_on>=f.registered_on AND (cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2::int[])))))
 FROM subscope_service_facts f JOIN laboratorium l ON l.id=f.lab LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id
 WHERE f.lab=ANY($1::uuid[]) AND `+selectedService+`
 GROUP BY f.lab,l.nama,s.kode,s.nama,f.subscope_id ORDER BY l.nama,s.kode NULLS LAST`, ids, years, selected, measurement)
	if err != nil {
		return out, err
	}
	for _, r := range services {
		row := merge(r)
		row.Services = r.Services
	}
	authorizedBillingLabs := ids
	if len(billingLabIDs) > 0 {
		authorizedBillingLabs = billingLabIDs[0]
	}
	bills, err := loadBilling(ctx, db, authorizedBillingLabs, ids, years, selected, measurement)
	if err != nil {
		return out, err
	}
	for _, b := range bills {
		if b.Metadata {
			if b.Ambiguous > 0 {
				out.Notes = append(out.Notes, fmt.Sprintf("%d kode tagihan pada populasi lab/tahun yang dipilih mencakup lebih dari satu atribusi sublingkup/detail dengan nilai sama. Nilai dihitung sekali pada baris belum terpetakan; tidak dibagi atau dipindahkan saat filter berubah.", b.Ambiguous))
			}
			if b.Withheld > 0 {
				out.Notes = append(out.Notes, fmt.Sprintf("%d kode tagihan pada populasi lab/tahun yang dipilih tidak dialokasikan karena nilai bertentangan/tidak diketahui, nilai tidak positif, atau mencakup beberapa laboratorium yang berwenang. Tidak ada nilai yang dipilih atau dibagi secara arbitrer.", b.Withheld))
			}
			continue
		}
		row := merge(Row{LaboratoryID: b.Lab, LaboratoryName: b.LabName, Code: b.Code, Name: b.Name, Unassigned: b.Code == "unmapped"})
		row.Services.PaidBillingIndicative = b.Amount
	}
	out.Coverage, err = rows[Coverage](ctx, db, `WITH identities AS(SELECT f.kind,f.id,bool_or(f.mapping_state='MAPPED') mapped,bool_or(f.mapping_state='AMBIGUOUS') ambiguous,bool_or(f.mapping_state='EXCLUDED') excluded,count(DISTINCT f.subscope_id) scopes FROM subscope_record_facts f WHERE f.lab=ANY($1::uuid[]) AND `+recordPeriod+` GROUP BY f.kind,f.id)
 SELECT jsonb_build_object('kind',kind,'total',count(*),'mapped',count(*) FILTER(WHERE mapped),'unmapped',count(*) FILTER(WHERE NOT mapped AND NOT ambiguous AND NOT excluded),'ambiguous',count(*) FILTER(WHERE ambiguous),'excluded',count(*) FILTER(WHERE excluded),'multiScope',count(*) FILTER(WHERE scopes>1)) FROM identities GROUP BY kind ORDER BY kind`, ids, years)
	if err != nil {
		return out, err
	}
	sc, err := rows[Coverage](ctx, db, `WITH identities AS(SELECT 'REQUEST'::text kind,f.id,f.mapping_state FROM subscope_service_facts f WHERE f.lab=ANY($1::uuid[]) AND f.registered_on IS NOT NULL AND (cardinality($2::int[])=0 OR extract(year FROM f.registered_on)::int=ANY($2::int[])) UNION ALL SELECT 'CERTIFICATE',f.id,f.mapping_state FROM subscope_service_facts f WHERE f.lab=ANY($1::uuid[]) AND f.certificate_no IS NOT NULL AND (cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2::int[]))) SELECT jsonb_build_object('kind',kind,'total',count(DISTINCT id),'mapped',count(DISTINCT id) FILTER(WHERE mapping_state='MAPPED'),'unmapped',count(DISTINCT id) FILTER(WHERE mapping_state='UNMAPPED'),'ambiguous',count(DISTINCT id) FILTER(WHERE mapping_state='AMBIGUOUS'),'excluded',count(DISTINCT id) FILTER(WHERE mapping_state='EXCLUDED'),'multiScope',0) FROM identities GROUP BY kind ORDER BY kind`, ids, years)
	if err != nil {
		return out, err
	}
	out.Coverage = append(out.Coverage, sc...)
	out.Monthly, err = rows[Monthly](ctx, db, `WITH dates AS(SELECT f.lab,f.subscope_id,f.registered_on AS event_day,1 req,0 cert FROM subscope_service_facts f LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id WHERE f.lab=ANY($1::uuid[]) AND f.registered_on IS NOT NULL AND (cardinality($2::int[])=0 OR extract(year FROM f.registered_on)::int=ANY($2::int[])) AND `+selectedService+` UNION ALL SELECT f.lab,f.subscope_id,f.authorized_on,0,1 FROM subscope_service_facts f LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id WHERE f.lab=ANY($1::uuid[]) AND f.certificate_no IS NOT NULL AND f.authorized_on IS NOT NULL AND (cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2::int[])) AND `+selectedService+`) SELECT jsonb_build_object('laboratoryId',x.lab,'code',COALESCE(s.kode,'unmapped'),'name',COALESCE(s.nama,'Belum terpetakan'),'year',extract(year FROM event_day)::int,'month',extract(month FROM event_day)::int,'requests',sum(req),'certificates',sum(cert)) FROM dates x LEFT JOIN sub_lingkup_laboratorium s ON s.id=x.subscope_id GROUP BY x.lab,s.kode,s.nama,extract(year FROM event_day),extract(month FROM event_day) ORDER BY x.lab,extract(year FROM event_day),extract(month FROM event_day),s.kode`, ids, years, selected, measurement)
	if err != nil {
		return out, err
	}
	err = db.QueryRow(ctx, `SELECT COALESCE(max(f.registered_on) FILTER(WHERE cardinality($2::int[])=0 OR extract(year FROM f.registered_on)::int=ANY($2::int[]))::text,''),COALESCE(max(f.authorized_on) FILTER(WHERE cardinality($2::int[])=0 OR extract(year FROM f.authorized_on)::int=ANY($2::int[]))::text,'') FROM subscope_service_facts f LEFT JOIN sub_lingkup_laboratorium s ON s.id=f.subscope_id LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=f.measurement_id WHERE f.lab=ANY($1::uuid[]) AND `+selectedService, ids, years, selected, measurement).Scan(&out.Periods.RequestThrough, &out.Periods.CertificateThrough)
	if err != nil {
		return out, err
	}
	// An upload time or maximum event date is not an official source cutoff.
	err = db.QueryRow(ctx, `SELECT COALESCE((SELECT tanggal_data_sumber::text FROM batch_impor WHERE id=admin_sparta_active_batch()),'')`).Scan(&out.Periods.SourceCutoff)
	if err != nil {
		return out, fmt.Errorf("subscope source cutoff: %w", err)
	}
	return out, nil
}

type billingAttribution struct {
	Lab       string `json:"lab"`
	LabName   string `json:"labName"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Amount    int64  `json:"amount"`
	Metadata  bool   `json:"metadata"`
	Ambiguous int64  `json:"ambiguous"`
	Withheld  int64  `json:"withheld"`
}

// Resolve an invoice over the complete authorized population before applying
// display-lab, subscope or measurement filters. A filter cannot select one copy
// of a conflicting/repeated invoice and turn it into an attributed amount.
func loadBilling(ctx context.Context, db Querier, authorizedLabs, displayLabs []string, years []int, selected, measurement string) ([]billingAttribution, error) {
	return rows[billingAttribution](ctx, db, `WITH eligible AS (
 SELECT CASE WHEN NULLIF(trim(a.kode_tagihan),'') IS NULL THEN 'ID:'||a.id::text ELSE 'CODE:'||trim(a.kode_tagihan) END bill_key,
 f.lab,f.subscope_id,f.measurement_id,a.jumlah_rupiah
 FROM sparta_aktivitas_aktif a JOIN subscope_service_facts f ON f.id=a.permohonan_id
 WHERE f.lab=ANY($1::uuid[]) AND a.jenis='tagihan' AND NOT a.dihapus_di_sumber
 AND a.tanggal_bayar IS NOT NULL AND (cardinality($2::int[])=0 OR extract(year FROM a.tanggal_bayar)::int=ANY($2::int[]))
), invoices AS (
 SELECT bill_key,min(lab::text)::uuid lab,count(DISTINCT lab) lab_count,
 count(DISTINCT ROW(lab,subscope_id,measurement_id)) target_count,
 min(subscope_id::text)::uuid single_group,min(measurement_id::text)::uuid single_measurement,
 count(DISTINCT COALESCE(jumlah_rupiah::text,'NULL')) amount_count,min(jumlah_rupiah) amount,
 bool_or(lab=ANY($5::uuid[])) touches_display
 FROM eligible GROUP BY bill_key
), attributed AS (
 SELECT lab,CASE WHEN target_count=1 THEN single_group END subscope_id,
 CASE WHEN target_count=1 THEN single_measurement END measurement_id,amount
 FROM invoices WHERE lab_count=1 AND amount_count=1 AND amount>0
)
 SELECT jsonb_build_object('lab',p.lab,'labName',l.nama,'code',COALESCE(s.kode,'unmapped'),
 'name',COALESCE(s.nama,'Belum terpetakan'),'amount',sum(p.amount),'metadata',false)
 FROM attributed p JOIN laboratorium l ON l.id=p.lab LEFT JOIN sub_lingkup_laboratorium s ON s.id=p.subscope_id
 LEFT JOIN jenis_pengukuran_sublingkup d ON d.id=p.measurement_id
 WHERE p.lab=ANY($5::uuid[]) AND ($3='' OR s.kode=$3 OR $3='unmapped' AND p.subscope_id IS NULL) AND ($4='' OR d.kode=$4)
 GROUP BY p.lab,l.nama,s.kode,s.nama
 UNION ALL SELECT jsonb_build_object('metadata',true,
 'ambiguous',count(*) FILTER(WHERE lab_count=1 AND target_count>1 AND amount_count=1 AND amount>0),
 'withheld',count(*) FILTER(WHERE lab_count<>1 OR amount_count<>1 OR amount IS NULL OR amount<=0))
 FROM invoices WHERE touches_display`, authorizedLabs, years, selected, measurement, displayLabs)
}

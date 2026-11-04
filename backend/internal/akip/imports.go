package akip

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/httpwork"
)

var importWork = httpwork.New(1)

func sourceFingerprint(d Data) string {
	d.Value = nil
	d.TextValue = ""
	d.DefinitionConfirmed = false
	d.Definition = ""
	d.Basis = ""
	d.SourceCutoff = ""
	d.Notes = ""
	d.Numerator = nil
	d.Denominator = nil
	d.Baseline = nil
	d.BaselineYear = nil
	d.Evidence = nil
	d.Work = nil
	return fingerprint(d)
}
func compareCandidate(x ImportRow, existing Record) ImportRow {
	x.RecordID = existing.ID
	x.BaseRevision = existing.Revision
	before := existing.Data
	x.Before = &before
	if x.Status == "INVALID" || x.Status == "CONFLICT" || x.After == nil {
		return x
	}
	baseline := before
	if existing.SourceBaseline != nil {
		baseline = *existing.SourceBaseline
	}
	if sourceFingerprint(*x.After) == sourceFingerprint(baseline) {
		x.Status = "SAME"
	} else {
		x.Status = "CHANGED"
		x.Warnings = append(x.Warnings, "Perubahan sumber menjadi versi draf baru; publikasi sebelumnya tetap tersedia sampai versi baru diverifikasi.")
	}
	// Preserve native work and proofs when a new imported snapshot is applied.
	x.After.Work = existing.Data.Work
	seen := map[string]bool{}
	proofs := []Evidence{}
	for _, items := range [][]Evidence{x.After.Evidence, existing.Data.Evidence} {
		for _, proof := range items {
			key := digest(proof)
			if !seen[key] {
				proofs = append(proofs, proof)
				seen[key] = true
			}
		}
	}
	x.After.Evidence = proofs
	if len(proofs) > 30 {
		x.Status = "INVALID"
		x.Errors = append(x.Errors, "Bukti gabungan melampaui 30; tinjau rekaman sebelum menerapkan sumber baru.")
	}
	return x
}
func reconcileCandidates(ctx context.Context, tx pgx.Tx, rows []ImportRow) ([]ImportRow, error) {
	existing, e := queryRecords(ctx, tx, currentSelect+` ORDER BY r.id LIMIT 50000`)
	if e != nil {
		return nil, e
	}
	index := map[string]Record{}
	makeKey := func(kind, scope string, year int, period, key string) string {
		return kind + ":" + scope + ":" + strconv.Itoa(year) + ":" + period + ":" + key
	}
	baselines := map[string]Data{}
	baselineRows, e := tx.Query(ctx, `SELECT DISTINCT ON(rekaman_id)rekaman_id::text,data FROM akip_versi_rekaman WHERE baris_impor_id IS NOT NULL ORDER BY rekaman_id,urutan DESC`)
	if e != nil {
		return nil, e
	}
	for baselineRows.Next() {
		var id string
		var d Data
		if e = baselineRows.Scan(&id, &d); e != nil {
			break
		}
		baselines[id] = d
	}
	if e == nil {
		e = baselineRows.Err()
	}
	baselineRows.Close()
	if e != nil {
		return nil, e
	}
	for _, r := range existing {
		if d, ok := baselines[r.ID]; ok {
			r.SourceBaseline = &d
		}
		index[makeKey(r.Kind, r.Scope, r.Year, r.Period, r.SourceKey)] = r
	}
	certs := []string{}
	for _, r := range rows {
		if r.Kind == "SERVICE_RECONCILIATION" && contains(months, r.Sheet) && r.After != nil {
			certs = append(certs, r.After.Code)
		}
	}
	type fact struct {
		order, registration, field, date string
		price                            *int64
	}
	facts := map[string]fact{}
	requests := map[string]bool{}
	if len(certs) > 0 {
		result, e := tx.Query(ctx, `SELECT nomor_sertifikat,nomor_pesanan,COALESCE(nomor_registrasi,''),bidang_pengukuran,to_char(tanggal_pengesahan,'YYYY-MM-DD'),harga_tagihan_rupiah FROM fakta_sertifikat WHERE nomor_sertifikat=ANY($1::text[])`, certs)
		if e != nil {
			return nil, e
		}
		for result.Next() {
			var cert string
			var f fact
			if e = result.Scan(&cert, &f.order, &f.registration, &f.field, &f.date, &f.price); e != nil {
				break
			}
			facts[cert] = f
		}
		if e == nil {
			e = result.Err()
		}
		result.Close()
		if e != nil {
			return nil, e
		}
		result, e = tx.Query(ctx, `SELECT DISTINCT nomor_sertifikat_sumber FROM permohonan_layanan WHERE nomor_sertifikat_sumber=ANY($1::text[])`, certs)
		if e != nil {
			return nil, e
		}
		for result.Next() {
			var cert string
			if e = result.Scan(&cert); e != nil {
				break
			}
			requests[cert] = true
		}
		if e == nil {
			e = result.Err()
		}
		result.Close()
		if e != nil {
			return nil, e
		}
	}
	for i, x := range rows {
		if x.After == nil {
			continue
		}
		if x.Kind == "SERVICE_RECONCILIATION" && contains(months, x.Sheet) {
			values := map[string]string{}
			for _, v := range x.After.Fields {
				letters := strings.TrimRight(v.Cell, "0123456789")
				values[letters] = v.Value
			}
			f, ok := facts[x.After.Code]
			if ok {
				differences := []string{}
				if strings.TrimSpace(f.order) != strings.TrimSpace(values["G"]) {
					differences = append(differences, "nomor order")
				}
				if f.date != x.After.StartDate {
					differences = append(differences, "tanggal pengesahan")
				}
				if normalized(f.field) != normalized(values["P"]) {
					differences = append(differences, "bidang")
				}
				if n := num(values["F"]); n != nil && strconv.FormatFloat(*n, 'f', 0, 64) != f.registration {
					differences = append(differences, "nomor registrasi")
				}
				if len(differences) == 0 {
					x.Status = "SAME"
					x.Warnings = append(x.Warnings, "Identitas sertifikat/order/registrasi/pengesahan/bidang cocok. Ini bukan pemeriksaan kesamaan seluruh kontak, tahapan atau nilai tagihan.")
				} else {
					x.Status = "CONFLICT"
					x.Errors = append(x.Errors, "Berbeda dari fakta tersimpan: "+strings.Join(differences, ", "))
				}
			} else {
				x.Status = "CONFLICT"
				if requests[x.After.Code] {
					x.Errors = append(x.Errors, "Sertifikat belum ada pada fakta, tetapi permohonan dengan nomor sertifikat ini sudah ada. Rekonsiliasi pembaruan sumber layanan.")
				} else {
					x.Errors = append(x.Errors, "Nomor sertifikat belum cocok dengan fakta/nomor pada permohonan. Ini belum membuktikan permohonannya baru; periksa identitas sumber.")
				}
			}
			rows[i] = x
			continue
		}
		if old, ok := index[makeKey(x.Kind, x.Scope, x.Year, x.Period, x.Key)]; ok {
			x = compareCandidate(x, old)
		}
		rows[i] = x
	}
	return rows, nil
}
func (api *API) upload(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if e = a.writing(r, false, true); e != nil {
		respondError(w, e)
		return
	}
	r, release, e := importWork.Begin(w, r)
	if e != nil {
		if errors.Is(e, httpwork.ErrBusy) {
			w.Header().Set("Retry-After", "5")
			respondError(w, fail(429, "Workbook lain sedang diperiksa. Coba lagi sesaat."))
		} else {
			respondError(w, fail(503, "Pemeriksaan workbook belum dapat dimulai"))
		}
		return
	}
	defer release()
	r.Body = http.MaxBytesReader(w, r.Body, 18<<20)
	if e = r.ParseMultipartForm(1 << 20); e != nil {
		respondError(w, fail(400, "Upload XLSX maksimal 16 MiB"))
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, e := r.FormFile("file")
	if e != nil {
		respondError(w, fail(400, "Pilih workbook XLSX"))
		return
	}
	defer file.Close()
	fileName := path.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	if !strings.HasSuffix(strings.ToLower(fileName), ".xlsx") || len(fileName) > 240 || strings.ContainsAny(fileName, "\r\n\x00") {
		respondError(w, fail(400, "Nama berkas XLSX tidak valid"))
		return
	}
	content, e := io.ReadAll(io.LimitReader(file, 16<<20+1))
	if e != nil || len(content) > 16<<20 {
		respondError(w, fail(400, "Berkas melebihi batas 16 MiB"))
		return
	}
	year, e := strconv.Atoi(r.FormValue("year"))
	period, scope := r.FormValue("period"), r.FormValue("scope")
	if e != nil || !validPeriod(year, period) || !a.allows(scope) {
		respondError(w, fail(400, "Tahun, periode atau cakupan impor tidak valid"))
		return
	}
	candidates, warnings, e := parseWorkbook(content, year, period, scope)
	if e != nil {
		respondError(w, e)
		return
	}
	sum := sha256.Sum256(content)
	checksum := hex.EncodeToString(sum[:])
	tx, a, e := api.transaction(r, false, true)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	if !a.allows(scope) {
		respondError(w, fail(403, "Cakupan di luar akses akun"))
		return
	}
	if _, e = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,73029))`, checksum); e != nil {
		respondError(w, e)
		return
	}
	var prior string
	e = tx.QueryRow(r.Context(), `SELECT b.id::text FROM batch_impor b JOIN akip_impor i ON i.batch_id=b.id WHERE b.sistem_sumber='AKIP' AND b.checksum_berkas=$1`, checksum).Scan(&prior)
	if e == nil {
		b, e := loadBatch(r.Context(), tx, prior, a)
		if e != nil {
			respondError(w, e)
			return
		}
		if b.Year != year || b.Period != period || b.Scope != scope {
			respondError(w, fail(409, "Berkas identik sudah memiliki preview dengan metadata periode/cakupan berbeda. Gunakan preview yang sudah ada."))
			return
		}
		respond(w, 200, map[string]any{"batch": b, "replayed": true})
		return
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		respondError(w, e)
		return
	}
	candidates, e = reconcileCandidates(r.Context(), tx, candidates)
	if e != nil {
		respondError(w, e)
		return
	}
	var batchID string
	e = tx.QueryRow(r.Context(), `INSERT INTO batch_impor(sistem_sumber,nama_berkas_asli,checksum_berkas,status,total_baris,diunggah_oleh_pengguna_id)VALUES('AKIP',$1,$2,'VALIDATING',$3,$4::uuid)RETURNING id::text`, fileName, checksum, len(candidates), a.ID).Scan(&batchID)
	if e != nil {
		respondError(w, e)
		return
	}
	_, e = tx.Exec(r.Context(), `INSERT INTO akip_impor(batch_id,tahun,periode,cakupan,peringatan,isi_berkas)VALUES($1::uuid,$2,$3,$4,$5::jsonb,$6)`, batchID, year, period, scope, warnings, content)
	if e != nil {
		respondError(w, e)
		return
	}
	// Several candidates may come from one physical PK/manual-source row.
	// The shared ledger stores that row once; candidate identities are separate.
	sourceIDs := map[string]int64{}
	for _, x := range candidates {
		rowKey := x.Sheet + ":" + strconv.Itoa(x.Row)
		sourceID, ok := sourceIDs[rowKey]
		if !ok {
			e = tx.QueryRow(r.Context(), `INSERT INTO baris_impor(batch_impor_id,lembar_sumber,nomor_baris_sumber,data_mentah,status_validasi,jenis_entitas_tujuan)VALUES($1::uuid,$2,$3,$4::jsonb,'PREVIEW','akip_candidate')RETURNING id`, batchID, x.Sheet, x.Row, x.Raw).Scan(&sourceID)
			if e != nil {
				respondError(w, e)
				return
			}
			sourceIDs[rowKey] = sourceID
		}
		x.Raw = nil
		_, e = tx.Exec(r.Context(), `INSERT INTO akip_kandidat_impor(baris_id,jenis,cakupan,tahun,periode,kunci_sumber,klasifikasi,data)VALUES($1,$2,$3,$4,$5,$6,$7,$8::jsonb)`, sourceID, x.Kind, x.Scope, x.Year, x.Period, x.Key, x.Status, x)
		if e != nil {
			respondError(w, e)
			return
		}
	}
	if _, e = tx.Exec(r.Context(), `UPDATE batch_impor SET total_baris=$2 WHERE id=$1::uuid`, batchID, len(sourceIDs)); e != nil {
		respondError(w, e)
		return
	}
	b, e := loadBatch(r.Context(), tx, batchID, a)
	if e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 201, map[string]any{"batch": b, "replayed": false})
}
func loadBatch(ctx context.Context, q queryer, id string, a actor) (Batch, error) {
	var b Batch
	e := q.QueryRow(ctx, `SELECT b.id::text,COALESCE(b.nama_berkas_asli,''),COALESCE(b.checksum_berkas,''),i.tahun,i.periode,i.cakupan,i.status,i.revisi,to_char(b.diunggah_pada,'YYYY-MM-DD"T"HH24:MI:SSOF'),i.peringatan FROM akip_impor i JOIN batch_impor b ON b.id=i.batch_id WHERE i.batch_id=$1::uuid AND i.cakupan=ANY($2::text[])`, id, a.Scopes).Scan(&b.ID, &b.FileName, &b.Checksum, &b.Year, &b.Period, &b.Scope, &b.Status, &b.Revision, &b.CreatedAt, &b.Warnings)
	if errors.Is(e, pgx.ErrNoRows) {
		return b, fail(404, "Preview impor tidak ditemukan")
	}
	if e != nil {
		return b, e
	}
	b.FileURL = "/api/akip/imports/" + b.ID + "/file"
	rows, e := q.Query(ctx, `SELECT CASE WHEN d.kandidat_id IS NOT NULL THEN 'APPLIED' ELSE k.klasifikasi END,count(*)FROM akip_kandidat_impor k JOIN baris_impor r ON r.id=k.baris_id LEFT JOIN akip_impor_diterapkan d ON d.kandidat_id=k.id WHERE r.batch_impor_id=$1::uuid GROUP BY 1`, id)
	if e != nil {
		return b, e
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		var n int
		if e = rows.Scan(&s, &n); e != nil {
			return b, e
		}
		switch s {
		case "NEW":
			b.Counts.New = n
		case "CHANGED":
			b.Counts.Changed = n
		case "SAME":
			b.Counts.Same = n
		case "CONFLICT":
			b.Counts.Conflict = n
		case "INVALID":
			b.Counts.Invalid = n
		case "SKIPPED":
			b.Counts.Skipped = n
		case "APPLIED":
			b.Counts.Applied = n
		}
	}
	return b, rows.Err()
}

func (api *API) sourceFile(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Berkas sumber operasional memerlukan hak pengelola AKIP"))
		return
	}
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		respondError(w, fail(400, "Identitas sumber tidak valid"))
		return
	}
	var content []byte
	e = api.db.QueryRow(r.Context(), `SELECT isi_berkas FROM akip_impor WHERE batch_id=$1::uuid AND cakupan=ANY($2::text[])`, id, a.Scopes).Scan(&content)
	if errors.Is(e, pgx.ErrNoRows) {
		respondError(w, fail(404, "Berkas sumber tidak tersedia"))
		return
	}
	if e != nil {
		respondError(w, e)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="akip-source-`+id+`.xlsx"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(content)
}
func (api *API) imports(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Preview sumber memerlukan hak pengelola AKIP"))
		return
	}
	year, _, scopes, e := filter(r, a)
	if e != nil {
		respondError(w, e)
		return
	}
	page, size, e := pagination(r)
	if e != nil {
		respondError(w, e)
		return
	}
	var total int
	e = api.db.QueryRow(r.Context(), `SELECT count(*) FROM akip_impor WHERE tahun=$1 AND cakupan=ANY($2::text[])`, year, scopes).Scan(&total)
	if e != nil {
		respondError(w, e)
		return
	}
	rs, e := api.db.Query(r.Context(), `SELECT i.batch_id::text FROM akip_impor i JOIN batch_impor b ON b.id=i.batch_id WHERE i.tahun=$1 AND i.cakupan=ANY($2::text[])ORDER BY b.diunggah_pada DESC,i.batch_id LIMIT $3 OFFSET $4`, year, scopes, size, (page-1)*size)
	if e != nil {
		respondError(w, e)
		return
	}
	ids := []string{}
	for rs.Next() {
		var id string
		if e = rs.Scan(&id); e != nil {
			break
		}
		ids = append(ids, id)
	}
	if e == nil {
		e = rs.Err()
	}
	rs.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	out := []Batch{}
	for _, id := range ids {
		b, e := loadBatch(r.Context(), api.db, id, a)
		if e != nil {
			respondError(w, e)
			return
		}
		out = append(out, b)
	}
	respond(w, 200, map[string]any{"access": a.Access, "rows": out, "total": total, "page": page, "pageSize": size})
}
func (api *API) preview(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	if a.AggregateOnly {
		respondError(w, fail(403, "Isi sumber impor memerlukan hak pengelola AKIP"))
		return
	}
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		respondError(w, fail(400, "Identitas preview tidak valid"))
		return
	}
	b, e := loadBatch(r.Context(), api.db, id, a)
	if e != nil {
		respondError(w, e)
		return
	}
	page, size, e := pagination(r)
	if e != nil {
		respondError(w, e)
		return
	}
	status := r.URL.Query().Get("status")
	if status != "" && !contains([]string{"NEW", "CHANGED", "SAME", "CONFLICT", "INVALID", "SKIPPED", "APPLIED"}, status) {
		respondError(w, fail(400, "Filter status tidak valid"))
		return
	}
	base := ` FROM akip_kandidat_impor k JOIN baris_impor x ON x.id=k.baris_id LEFT JOIN akip_impor_diterapkan d ON d.kandidat_id=k.id WHERE x.batch_impor_id=$1::uuid AND($2='' OR CASE WHEN d.kandidat_id IS NOT NULL THEN 'APPLIED' ELSE k.klasifikasi END=$2)`
	var total int
	e = api.db.QueryRow(r.Context(), `SELECT count(*)`+base, id, status).Scan(&total)
	if e != nil {
		respondError(w, e)
		return
	}
	rs, e := api.db.Query(r.Context(), `SELECT k.id::text,k.data,d.kandidat_id IS NOT NULL`+base+` ORDER BY x.lembar_sumber,x.nomor_baris_sumber,k.cakupan,k.periode,k.id LIMIT $3 OFFSET $4`, id, status, size, (page-1)*size)
	if e != nil {
		respondError(w, e)
		return
	}
	out := []ImportRow{}
	for rs.Next() {
		var row ImportRow
		var id string
		var applied bool
		if e = rs.Scan(&id, &row, &applied); e != nil {
			break
		}
		row.ID = id
		if applied {
			row.Status = "APPLIED"
		}
		out = append(out, row)
	}
	if e == nil {
		e = rs.Err()
	}
	rs.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, map[string]any{"access": a.Access, "batch": b, "rows": out, "total": total, "page": page, "pageSize": size})
}

type applyInput struct {
	RequestID    string   `json:"requestId"`
	Revision     int      `json:"revision"`
	SelectedRows []string `json:"selectedRows"`
}

func (api *API) apply(w http.ResponseWriter, r *http.Request) {
	var in applyInput
	if e := decode(w, r, &in); e != nil {
		respondError(w, e)
		return
	}
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) || !uuidPattern.MatchString(in.RequestID) || in.Revision < 1 || len(in.SelectedRows) < 1 || len(in.SelectedRows) > 500 {
		respondError(w, fail(400, "Pilih 1 sampai 500 kandidat dan revisi preview yang valid"))
		return
	}
	sort.Strings(in.SelectedRows)
	seen := map[string]bool{}
	for _, v := range in.SelectedRows {
		if !uuidPattern.MatchString(v) || seen[v] {
			respondError(w, fail(400, "Identitas kandidat harus unik dan valid"))
			return
		}
		seen[v] = true
	}
	tx, a, e := api.transaction(r, false, false)
	if e != nil {
		respondError(w, e)
		return
	}
	defer tx.Rollback(r.Context())
	hash := digest([]any{id, in})
	old, found, e := replay(r.Context(), tx, in.RequestID, a.ID, "APPLY", hash)
	if e != nil {
		respondError(w, e)
		return
	}
	if found {
		respond(w, 200, old)
		return
	}
	var revision int
	var scope string
	e = tx.QueryRow(r.Context(), `SELECT revisi,cakupan FROM akip_impor WHERE batch_id=$1::uuid FOR UPDATE`, id).Scan(&revision, &scope)
	if errors.Is(e, pgx.ErrNoRows) {
		respondError(w, fail(404, "Preview tidak ditemukan"))
		return
	}
	if e != nil {
		respondError(w, e)
		return
	}
	if !a.allows(scope) {
		respondError(w, fail(403, "Cakupan di luar akses akun"))
		return
	}
	if revision != in.Revision {
		respondError(w, fail(409, "Preview sudah berubah. Muat ulang sebelum menerapkan"))
		return
	}
	rs, e := tx.Query(r.Context(), `SELECT k.id::text,k.baris_id,k.data,EXISTS(SELECT 1 FROM akip_impor_diterapkan d WHERE d.kandidat_id=k.id)FROM akip_kandidat_impor k JOIN baris_impor x ON x.id=k.baris_id WHERE x.batch_impor_id=$1::uuid AND k.id=ANY($2::uuid[])ORDER BY k.id`, id, in.SelectedRows)
	if e != nil {
		respondError(w, e)
		return
	}
	selected := []ImportRow{}
	for rs.Next() {
		var row ImportRow
		var cid string
		var sourceID int64
		var done bool
		if e = rs.Scan(&cid, &sourceID, &row, &done); e != nil {
			break
		}
		if done {
			e = fail(409, "Kandidat telah diterapkan; muat ulang preview")
			break
		}
		row.ID = cid
		row.SourceRowID = sourceID
		selected = append(selected, row)
	}
	if e == nil {
		e = rs.Err()
	}
	rs.Close()
	if e != nil {
		respondError(w, e)
		return
	}
	if len(selected) != len(in.SelectedRows) {
		respondError(w, fail(400, "Sebagian kandidat tidak termasuk batch ini"))
		return
	}
	for _, row := range selected {
		if !a.allows(row.Scope) || row.After == nil || len(row.Errors) > 0 || row.Status != "NEW" && row.Status != "CHANGED" {
			respondError(w, fail(409, "Hanya kandidat baru/berubah yang valid dapat diterapkan"))
			return
		}
		in0 := Input{RequestID: in.RequestID, Revision: row.BaseRevision, Kind: row.Kind, Scope: row.Scope, Year: row.Year, Period: row.Period, SourceKey: row.Key, Data: *row.After}
		if e = in0.validate(); e != nil {
			respondError(w, e)
			return
		}
		_, vid, _, e := appendVersion(r.Context(), tx, a, row.RecordID, in0, &row.SourceRowID)
		if e != nil {
			respondError(w, e)
			return
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO akip_impor_diterapkan(kandidat_id,versi_id,aktor_id)VALUES($1::uuid,$2::uuid,$3::uuid)`, row.ID, vid, a.ID)
		if e != nil {
			respondError(w, e)
			return
		}
	}
	var remains int
	e = tx.QueryRow(r.Context(), `SELECT count(*)FROM akip_kandidat_impor k JOIN baris_impor x ON x.id=k.baris_id WHERE x.batch_impor_id=$1::uuid AND k.klasifikasi IN('NEW','CHANGED')AND NOT EXISTS(SELECT 1 FROM akip_impor_diterapkan d WHERE d.kandidat_id=k.id)`, id).Scan(&remains)
	status := "PARTIAL"
	if remains == 0 {
		status = "APPLIED"
	}
	if e == nil {
		_, e = tx.Exec(r.Context(), `UPDATE akip_impor SET revisi=revisi+1,status=$2 WHERE batch_id=$1::uuid`, id, status)
	}
	if e == nil {
		_, e = tx.Exec(r.Context(), `UPDATE batch_impor SET status='PARTIALLY_ACCEPTED',baris_diterima=(SELECT count(DISTINCT x.id)FROM akip_impor_diterapkan d JOIN akip_kandidat_impor k ON k.id=d.kandidat_id JOIN baris_impor x ON x.id=k.baris_id WHERE x.batch_impor_id=$1::uuid),diterapkan_pada=now()WHERE id=$1::uuid`, id)
	}
	result := map[string]any{"id": id, "revision": revision + 1, "applied": len(selected), "replayed": false}
	if e == nil {
		e = remember(r.Context(), tx, in.RequestID, a.ID, "APPLY", hash, "", "", id, result)
	}
	if e == nil {
		e = tx.Commit(r.Context())
	}
	if e != nil {
		respondError(w, e)
		return
	}
	respond(w, 200, result)
}

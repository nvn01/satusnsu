package sistu

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

const orderProjection = `SELECT jsonb_build_object('id',p.id,'order',COALESCE(p.nomor_pesanan,''),'registration',COALESCE(p.nomor_registrasi,''),'customer',COALESCE(p.nama_pemilik,''),'instrument',COALESCE(p.nama_alat,''),'serial',COALESCE(p.nomor_seri,''),'insitu',p.insitu,'registered',COALESCE(p.tanggal_daftar::text,''),'start',COALESCE(p.tanggal_mulai_pengukuran::text,''),'finish',COALESCE(p.tanggal_selesai_pengukuran::text,''),'status',COALESCE(p.status_sumber,''),'source',p.sumber,'sourceId',p.id_sumber) FROM sparta_permohonan_aktif p`
const feedbackOptionQuery = `SELECT jsonb_build_object('id',f.id,'kind','FEEDBACK','title','Masukan P04 · '||left(f.kunci_awal,12),'label',COALESCE((SELECT kode_status FROM riwayat_tindak_lanjut_masukan WHERE tindak_lanjut_id=f.id ORDER BY revisi DESC LIMIT 1),'Belum ditangani'),'parentId',f.kunci_awal,'source','Tindak lanjut masukan P04','state','RECORDED','revision',f.revisi,'checksum','','sourceUrl','','hasFile',false) FROM tindak_lanjut_masukan f WHERE f.laboratorium_id=ANY($1::uuid[])`

func readWorkOrigin(ctx context.Context, db querier, lab, kind, id string) (*EvidenceOption, error) {
	var query string
	var err error
	if kind == "FEEDBACK" {
		query = feedbackOptionQuery
	} else {
		query, _, err = evidenceTargetQuery(kind)
	}
	if err != nil {
		return nil, err
	}
	rows, err := loadRows[EvidenceOption](ctx, db, `SELECT x.item FROM (`+query+`) x(item) WHERE x.item->>'id'=$2`, []string{lab}, id)
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 {
		return nil, fail(400, "Sumber tidak ditemukan dalam lab yang sama")
	}
	return &rows[0], nil
}
func (api *API) workOptions(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	kind, q := r.URL.Query().Get("kind"), strings.TrimSpace(r.URL.Query().Get("q"))
	if !text(q, 200, false) {
		respondError(w, fail(400, "Pencarian terlalu panjang"))
		return
	}
	if kind == "ORDER" {
		rows, err := loadRows[map[string]any](r.Context(), api.db, orderProjection+` WHERE p.laboratorium_id=ANY($1::uuid[]) AND strpos(lower(COALESCE(p.nomor_pesanan,'')||' '||COALESCE(p.nama_pemilik,'')||' '||COALESCE(p.nomor_registrasi,'')),lower($2))>0 ORDER BY p.tanggal_daftar DESC NULLS LAST,p.id LIMIT 51`, ids, q)
		if err != nil {
			respondError(w, err)
			return
		}
		more := len(rows) > 50
		if more {
			rows = rows[:50]
		}
		respond(w, 200, map[string]any{"items": rows, "more": more})
		return
	}
	query := feedbackOptionQuery
	if kind != "FEEDBACK" {
		respondError(w, fail(400, "Gunakan pemilih bukti atau asal yang sesuai"))
		return
	}
	rows, err := loadRows[EvidenceOption](r.Context(), api.db, `SELECT x.item FROM (`+query+`) x(item) WHERE strpos(lower(x.item::text),lower($2))>0 ORDER BY x.item->>'title' LIMIT 101`, ids, q)
	if err != nil {
		respondError(w, err)
		return
	}
	more := len(rows) > 100
	if more {
		rows = rows[:100]
	}
	respond(w, 200, map[string]any{"items": rows, "more": more})
}

func (api *API) exportWorks(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := readWorks(r.Context(), api.db, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "WORK", func(s Work) string { return s.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	data, equipment, orders, proofs := [][]string{}, [][]string{}, [][]string{}, [][]string{}
	for _, item := range items {
		if !workMatches(item, r) {
			continue
		}
		versions, e := loadRows[WorkVersion](r.Context(), api.db, `SELECT `+workVersionJSON+` FROM versi_pekerjaan_sistu v WHERE pekerjaan_id=$1::uuid ORDER BY urutan`, item.ID)
		if e != nil {
			respondError(w, e)
			return
		}
		for _, v := range versions {
			dest, purpose, outText, inDate, inText, team, approval, minutes := "", "", "", "", "", "", "", ""
			if v.Insitu != nil {
				a := v.Insitu
				dest, purpose, outText, inDate, inText, team, approval, minutes = a.Destination, a.Purpose, a.DepartureText, a.ReturnDate, a.ReturnText, a.Team, a.Approval, a.MinutesNumber
			}
			problem, objective, plan, resources, assignee, due, schedule, action, root, effect := "", "", "", "", "", "", "", "", "", ""
			if v.Quality != nil {
				q := v.Quality
				problem, objective, plan, resources, assignee, due, schedule, action, root, effect = q.Problem, q.Objective, q.Plan, q.Resources, q.Assignee, q.DueDate, q.ScheduleText, q.Action, q.RootCause, q.Effectiveness
			}
			originID, originKind := "", ""
			if v.Origin != nil {
				originID, originKind = v.Origin.ID, v.Origin.Kind
			}
			data = append(data, []string{item.ID, item.Kind, item.Code, v.ID, strconv.Itoa(v.Sequence), v.Title, strings.Join(v.Fields, "; "), v.State, v.Phase, describeDate(v.Date, v.Year), dest, purpose, outText, inDate, inText, team, approval, minutes, problem, objective, plan, resources, assignee, due, schedule, action, root, effect, v.Verification, v.VerifiedOn, v.Verifier, originKind, originID, v.Source, v.Notes})
			for i, a := range v.Equipment {
				equipment = append(equipment, []string{item.ID, v.ID, strconv.Itoa(i + 1), a.AssetID, a.Name, a.Identity, a.Quantity, a.OutgoingCondition, a.OutgoingInspector, a.ReturningCondition, a.ReturningInspector, a.Source})
			}
			for _, o := range v.Orders {
				row := []string{item.ID, v.ID}
				for _, key := range []string{"id", "order", "registration", "customer", "instrument", "serial", "insitu", "registered", "start", "finish", "status", "source", "sourceId"} {
					value := ""
					if raw := o[key]; raw != nil {
						switch a := raw.(type) {
						case string:
							value = a
						case bool:
							value = strconv.FormatBool(a)
						}
					}
					row = append(row, value)
				}
				orders = append(orders, row)
			}
			for _, p := range v.Proofs {
				t := p.Target
				proofs = append(proofs, []string{item.ID, v.ID, p.DocumentVersionID, p.Purpose, p.Section, t.Title, t.Label, strconv.Itoa(t.Revision), t.State, t.Source, t.Checksum})
			}
		}
	}
	err = exportBook(w, "Sistu M4: seluruh versi dari identitas sesuai filter. Tanggal dan tahap mengikuti sumber; bukti tidak menyatakan pembayaran/akreditasi. Koreksi tidak menimpa versi lama.", "kegiatan-tindakan-sistu.xlsx", []string{"ID rekaman", "Jenis", "Kode", "ID versi", "Urutan", "Judul", "Lingkup", "Status rekaman", "Tahap", "Tanggal / tahun sumber", "Tujuan insitu", "Keperluan", "Teks tanggal keluar", "Tanggal kembali", "Teks tanggal kembali", "Tim", "Persetujuan tercatat", "Nomor berita acara", "Masalah / peluang", "Tujuan peningkatan", "Rencana", "Sumber daya", "Penanggung jawab", "Target tanggal", "Teks jadwal", "Tindakan aktual", "Akar masalah", "Efektivitas", "Hasil verifikasi", "Tanggal verifikasi", "Pemeriksa", "Jenis asal", "ID asal", "Sumber", "Catatan"}, data,
		exportSheet{name: "Peralatan", headers: []string{"ID rekaman", "ID versi", "Urutan", "ID alat", "Nama", "Identitas sumber", "Jumlah sumber", "Kondisi keluar", "Pemeriksa keluar", "Kondisi kembali", "Pemeriksa kembali", "Sumber"}, rows: equipment},
		exportSheet{name: "Order", headers: []string{"ID rekaman", "ID versi", "ID permohonan", "Nomor order", "Registrasi", "Pelanggan", "Alat pelanggan", "Serial", "Insitu sumber", "Daftar", "Mulai pengukuran", "Selesai pengukuran", "Status sumber", "Sumber", "ID sumber"}, rows: orders},
		exportSheet{name: "Bukti", headers: []string{"ID rekaman", "ID versi", "ID versi dokumen", "Kegunaan", "Bagian / sel", "Judul", "Label versi", "Revisi saat ditautkan", "Status saat ditautkan", "Sumber", "SHA256"}, rows: proofs})
	if err != nil {
		respondError(w, err)
	}
}

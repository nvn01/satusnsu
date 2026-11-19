package adminops

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestCustomerExtractionProfileRetainsEarlierEvidence(t *testing.T) {
	contracts, err := selectedV2Catalog(v2PublicationTables())
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(contracts)
	profile := rawSourceProfile(contracts, true)
	if len(profile) != 64 || rawSourceProfile(contracts, false) != "legacy" {
		t.Fatal("missing extraction identity")
	}
	copy := slices.Clone(contracts)
	slices.Reverse(copy)
	for i := range copy {
		copy[i].ImportedColumns = slices.Clone(copy[i].ImportedColumns)
		slices.Reverse(copy[i].ImportedColumns)
	}
	if rawSourceProfile(copy, true) != profile {
		t.Fatal("ordering changed a contract's identity")
	}
	old := v2PublicationTables()
	delete(old, "kalibrasi_alat")
	legacy, err := selectedV2Catalog(old)
	if err != nil || rawSourceProfile(legacy, true) == profile {
		t.Fatal("a richer extraction would reuse the old raw batch", err)
	}
	withoutNotes := v2PublicationTables()
	registration := withoutNotes["kalibrasi"]
	registration.columns = slices.DeleteFunc(slices.Clone(registration.columns), func(column string) bool { return column == "catatan_tambahan" })
	withoutNotes["kalibrasi"] = registration
	previous, err := selectedV2Catalog(withoutNotes)
	if err != nil || rawSourceProfile(previous, true) == profile {
		t.Fatal("source notes would reuse an immutable batch that omitted them", err)
	}
	for i := range copy {
		if copy[i].Decision == "included" {
			copy[i].IdentityKind = "source_key"
			break
		}
	}
	if rawSourceProfile(copy, true) == profile {
		t.Fatal("identity contract was not versioned")
	}
	after, _ := json.Marshal(contracts)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("profile calculation mutated extraction")
	}
}

func TestCustomerSourceKeepsOrderAndMasterEvidenceSeparate(t *testing.T) {
	contracts, err := selectedV2Catalog(v2PublicationTables())
	if err != nil {
		t.Fatal(err)
	}
	fixture := reconciliationFixture(contracts, map[string][]map[string]string{
		"kalibrasi":           {{"id": previewWideKey, "is_internal": "1", "tempat_kalibrasi": "'INSITU'", "catatan_tambahan": "'Catatan umum, bukan alasan keputusan\\nBaris kedua'"}},
		"kalibrasi_alat":      {{"kalibrasi_id": previewWideKey, "master_pemilik_alat_id": "19", "nama_pemilik_alat": "'Nama pada order'", "alamat_pemilik_alat": "'Alamat pada order'"}},
		"master_pemilik_alat": {{"id": "19", "nama_pemilik_alat": "'Nama master berbeda'", "alamat_pemilik_alat": "'Alamat master berbeda'", "no_kontak_pic": "'PRIVATE-CONTACT'"}},
	})
	values := map[string]sourceValues{}
	_, err = extractWithCatalog(context.Background(), strings.NewReader(fixture), combinedSourceVersion, contracts, func(row extractedRow) error {
		var fields sourceValues
		if err := json.Unmarshal(row.Data, &fields); err != nil {
			return err
		}
		values[row.Table] = fields
		if strings.Contains(string(row.Data), "PRIVATE-CONTACT") {
			t.Fatal("unused contact field retained")
		}
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if values["kalibrasi"].key("id") != previewWideKey || values["kalibrasi"].key("is_internal") != "1" || values["kalibrasi_alat"].key("kalibrasi_id") != previewWideKey ||
		values["kalibrasi_alat"].text("nama_pemilik_alat") != "Nama pada order" || values["master_pemilik_alat"].text("nama_pemilik_alat") != "Nama master berbeda" {
		t.Fatal("literal order/master evidence lost")
	}
	if values["kalibrasi"].text("catatan_tambahan") != "Catatan umum, bukan alasan keputusan\nBaris kedua" {
		t.Fatal("literal multiline source note was lost or classified")
	}
}

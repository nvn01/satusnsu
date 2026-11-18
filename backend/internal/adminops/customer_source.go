package adminops

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
)

// A file may be read with a richer contract later. Keep the original raw rows,
// counts and coverage immutable instead of changing the old checksum's batch.
func rawSourceProfile(contracts []sourceContract, versioned bool) string {
	if !versioned {
		return "legacy"
	}
	type shape struct {
		Table          string
		Columns        []string
		IdentityKind   string
		IdentityColumn *string
	}
	selected := []shape{}
	for _, contract := range contracts {
		if contract.Decision != "included" {
			continue
		}
		columns := append([]string(nil), contract.ImportedColumns...)
		sort.Strings(columns)
		selected = append(selected, shape{contract.Table, columns, contract.IdentityKind, contract.IdentityColumn})
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i].Table < selected[j].Table })
	encoded, _ := json.Marshal(selected)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

package sistu

import (
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestRequestedRegisterPage(t *testing.T) {
	for raw, want := range map[string]int{"": 0, "firstPage=1": 1, "registerPage=1": 1, "registerPage=12": 12} {
		q, _ := url.ParseQuery(raw)
		if got, err := requestedRegisterPage(q); err != nil || got != want {
			t.Errorf("%s: got %d, %v", raw, got, err)
		}
	}
	for _, raw := range []string{"registerPage=", "registerPage=0", "registerPage=-1", "registerPage=1.5", "registerPage=2147483648", "registerPage=1&registerPage=2", "firstPage=1&registerPage=2"} {
		q, _ := url.ParseQuery(raw)
		if _, err := requestedRegisterPage(q); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestRegisterSearchPrioritizesExactSerialBeforePaging(t *testing.T) {
	p := registerPage{}
	for i := 0; i < 23; i++ {
		p.Assets = append(p.Assets, Asset{ID: strconv.Itoa(i), Serial: "12-" + strconv.Itoa(i)})
	}
	p.Assets = append(p.Assets, Asset{ID: "exact", Serial: "12"}, Asset{Serial: "12", State: "ARCHIVED"})
	for _, q := range []string{"12", "sn12", "SN+12"} {
		req := httptest.NewRequest("GET", "/api/sistu?q="+q, nil)
		first, err := p.filtered(req, "assets", 1)
		if err != nil || first.Total != 24 || len(first.Assets) != 20 || first.Assets[0].ID != "exact" || first.Assets[1].ID != "0" {
			t.Fatal("missing serial priority", q, err)
		}
		last, err := p.filtered(req, "assets", 2)
		if err != nil || len(last.Assets) != 4 || last.Assets[0].ID != "19" || last.Assets[3].ID != "22" {
			t.Fatal("wrong page boundary", q, err)
		}
	}
}

func TestRegisterFilterLimitsCountCharacters(t *testing.T) {
	for _, catalog := range []string{"assets", "documents"} {
		for key, limit := range map[string]int{"q": 200, "field": 80} {
			for _, n := range []int{limit, limit + 1} {
				query := url.Values{key: {strings.Repeat("µ", n)}}
				req := httptest.NewRequest("GET", "/api/sistu?"+query.Encode(), nil)
				_, err := (registerPage{}).filtered(req, catalog, 1)
				if (err != nil) != (n > limit) {
					t.Errorf("%s %s with %d characters: %v", catalog, key, n, err)
				}
			}
		}
	}
}

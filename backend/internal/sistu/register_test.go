package sistu

import (
	"net/url"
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

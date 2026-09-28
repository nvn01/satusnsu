package portal

import "testing"

func TestMRQServiceScope(t *testing.T) {
	cases := map[string]string{
		"Anak timbangan":                  "Massa",
		"Pressure Measuring Device (PMD)": "Tekanan",
		"Load Cell":                       "Gaya",
		"Micropipet":                      "Volume",
		"Torque Transducer":               "Torsi",
		"Hidrometer (specific gravity)":   "Densitas",
		"Flowmeter media air":             "Flow",
		"Ventilator Tester":               "Flow",
		"Dead Weight Tester (DWT)":        "Massa",
		"":                                "Lainnya",
	}
	for source, want := range cases {
		if got := mrqScope(source); got != want {
			t.Errorf("%q: got %q, want %q", source, got, want)
		}
	}
}

func TestMRQProvinceRequiresExplicitProvince(t *testing.T) {
	cases := map[string]string{
		"Batam, Kepulauan Riau": "Kepulauan Riau",
		"Jakarta Selatan":       "DKI Jakarta",
		"Bandung":               "",
		"":                      "",
	}
	for address, want := range cases {
		if got := mrqProvince(address); got != want {
			t.Errorf("%q: got %q, want %q", address, got, want)
		}
	}
}

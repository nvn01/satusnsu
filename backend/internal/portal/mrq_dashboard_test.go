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

func TestMRQProvinceRecognition(t *testing.T) {
	cases := map[string]string{
		"Batam, Kepulauan Riau":                                         "Kepulauan Riau",
		"Jakarta Selatan":                                               "DKI Jakarta",
		"Jl. Raya Jakarta Bogor KM. 26, Ciracas":                        "DKI Jakarta",
		"Jl. Pasteur No. 27 Bandung":                                    "Jawa Barat",
		"JL. BELIMBING, KEC. MEDAN SATRIA, KOTA BEKASI 17131":           "Jawa Barat",
		"Kawasan Sains dan Teknologi BJ Habibie Gedung 220 Setu":        "Banten",
		"Jl. Sumatra No. 33, Surabaya, Jawa Timur 60281, Kota Surabaya": "Jawa Timur",
		"Jl. Simongan No.131, Semarang 50148":                           "Jawa Tengah",
		"Jl. Sokonandi No. 9 Yogyakarta":                                "DI Yogyakarta",
		"Jl. Mayor Zen, Kota Palembang 30118":                           "Sumatera Selatan",
		"JL. PERINTIS KEMERDEKAAN KM. 11 MAKASSAR":                      "Sulawesi Selatan",
		"": "",
	}
	for address, want := range cases {
		if got := mrqProvince(address); got != want {
			t.Errorf("%q: got %q, want %q", address, got, want)
		}
	}
}

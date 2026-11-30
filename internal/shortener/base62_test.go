package shortener

import "testing"

func TestEncode(t *testing.T) {
	tests := []struct {
		id   uint64
		want string
	}{
		{0, "0"},
		{61, "Z"},
		{62, "10"},
		{100001, "q0V"},
		{100002, "q0W"},
	}

	for _, tc := range tests {
		got := Encode(tc.id)
		if got != tc.want {
			t.Errorf("Encode(%d) = %q; want %q", tc.id, got, tc.want)
		}
	}
}

func TestBuildSmartCode(t *testing.T) {
	tests := []struct {
		url  string
		id   uint64
		want string
	}{
		{"https://vivero.com/productos/macetas-de-ceramica", 100001, "macetas-q0V"},
		{"https://www.google.com", 100001, "google-q0V"},
		{"https://tienda.com.ar/jardin/plantas/12345", 100002, "plantas-q0W"},
	}

	for _, tc := range tests {
		got := BuildSmartCode(tc.url, tc.id)
		if got != tc.want {
			t.Errorf("BuildSmartCode(%q, %d) = %q; want %q", tc.url, tc.id, got, tc.want)
		}
	}
}

func TestSanitizeAlias(t *testing.T) {
	got, err := SanitizeAlias("Macetas de Jardín!")
	if err != nil || got != "macetas-de-jardin" {
		t.Fatalf("got %q, err %v; want 'macetas-de-jardin'", got, err)
	}

	if _, err := SanitizeAlias("swagger"); err != ErrReservedAlias {
		t.Fatalf("expected ErrReservedAlias, got %v", err)
	}
}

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

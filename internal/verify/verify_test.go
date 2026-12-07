package verify

import "testing"

func TestExtractCIDRs(t *testing.T) {
	data := []byte(`{"prefixes":["1.2.3.0/24","2001:db8::/32","4.5.6.7"],"nested":{"x":"10.0.0.0/8"}}`)
	got := ExtractCIDRs(data)
	want := map[string]bool{
		"1.2.3.0/24":    true,
		"2001:db8::/32": true,
		"4.5.6.7/32":    true,
		"10.0.0.0/8":    true,
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for _, p := range got {
		if !want[p] {
			t.Fatalf("unexpected prefix %s", p)
		}
	}
}

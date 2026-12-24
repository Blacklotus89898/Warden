package fix

import "testing"

func TestRaised(t *testing.T) {
	cases := []struct {
		cur, ceil, want int64
		ok              bool
	}{
		{256, 2048, 384, true}, {300, 2048, 512, true}, // 450 → next 64 = 512
		{1536, 2048, 2048, true}, {2048, 2048, 0, false}, {4096, 2048, 0, false},
	}
	for _, c := range cases {
		got, ok := Raised(c.cur, c.ceil)
		if got != c.want || ok != c.ok {
			t.Errorf("Raised(%d,%d) = %d,%v", c.cur, c.ceil, got, ok)
		}
	}
}

func TestParseMi(t *testing.T) {
	for in, want := range map[string]int64{"256Mi": 256, "1Gi": 1024, "0.5Gi": 512, "512M": 489, "268435456": 256, "1024Ki": 1, "1G": 954, "64k": 1} {
		if got, err := ParseMi(in); err != nil || got != want {
			t.Errorf("%s → %d, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "lots", "-1Gi", "1Ti5", "1e3", "0"} {
		if _, err := ParseMi(bad); err == nil {
			t.Errorf("%q must fail", bad)
		}
	}
}

func TestFormatMi(t *testing.T) {
	for in, want := range map[int64]string{384: "384Mi", 1024: "1Gi", 2048: "2Gi", 1088: "1088Mi"} {
		if got := FormatMi(in); got != want {
			t.Errorf("FormatMi(%d) = %s", in, got)
		}
	}
}

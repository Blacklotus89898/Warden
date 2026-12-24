package fix

import "testing"

func TestParseRulesStrict(t *testing.T) {
	r, err := ParseRules([]byte("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n    ceiling: 1Gi\n"))
	if err != nil || !r.Enabled {
		t.Fatal(err)
	}
	if rule, ok := r.Match(RaiseMemory, "linkding"); !ok || rule.Ceiling != "1Gi" {
		t.Error("must match with its ceiling")
	}
	if _, ok := r.Match(RevertImage, "linkding"); ok {
		t.Error("kind must match")
	}
	if _, ok := r.Match(RaiseMemory, "paste"); ok {
		t.Error("namespace must match")
	}
	for _, bad := range []string{
		"enabled: true\nrules:\n  - fix: restart\n",
		"enabled: true\nper_day: 1\n",
		"rules: [",
		"enabled: true\nrules:\n  - fix: raise-memory\n    ceiling: big\n",
		"enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n    per_day: 1\n",
	} {
		if _, err := ParseRules([]byte(bad)); err == nil {
			t.Errorf("%q must fail", bad)
		}
	}
	off, err := ParseRules([]byte("enabled: false\nrules:\n  - fix: revert-image\n    namespaces: [petal]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := off.Match(RevertImage, "petal"); ok {
		t.Error("disabled file matches nothing")
	}
}

func TestRuleCeilingMi(t *testing.T) {
	if got := (Rule{}).CeilingMi(2048); got != 2048 {
		t.Errorf("default ceiling = %d", got)
	}
	if got := (Rule{Ceiling: "1Gi"}).CeilingMi(2048); got != 1024 {
		t.Errorf("rule ceiling = %d", got)
	}
}

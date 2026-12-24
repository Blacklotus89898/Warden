package fix

import (
	"strings"
	"testing"
)

const path = "services/linkding/deployment.yaml"

func rules(t *testing.T, s string) Rules {
	r, err := ParseRules([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCheck(t *testing.T) {
	allow := rules(t, "enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n    ceiling: 1Gi\n  - fix: revert-image\n    namespaces: [linkding]\n")
	base := []byte(linkdingYAML)
	head := func(old, new string) []byte { return []byte(strings.Replace(linkdingYAML, old, new, 1)) }
	p, err := Check(allow, path, base, head("memory: 256Mi   #", "memory: 384Mi   #"))
	if err != nil || p.Kind != RaiseMemory || p.Old != "256Mi" || p.New != "384Mi" || p.Container != "app" || p.Namespace != "linkding" {
		t.Fatalf("valid raise: %+v %v", p, err)
	}
	if p, err := Check(allow, path, base, head(`"sissbruecker/linkding:1.31.0"`, `"sissbruecker/linkding:1.30.2"`)); err != nil || p.Kind != RevertImage {
		t.Errorf("valid image: %+v %v", p, err)
	}
	refused := map[string][]byte{
		"above ceiling": head("memory: 256Mi   #", "memory: 2Gi   #"),
		"lower memory":  head("memory: 256Mi   #", "memory: 128Mi   #"),
		"two scalars":   []byte(strings.Replace(string(head("memory: 256Mi   #", "memory: 384Mi   #")), "image: envoy:1", "image: envoy:2", 1)),
		"replicas":      head("    spec:\n      containers:", "    spec:\n      hostNetwork: true\n      containers:"),
		"request":       head("memory: 128Mi", "memory: 192Mi"),
		"comment":       head("# renovate pins this", "# changed"),
		"no change":     base,
	}
	for name, h := range refused {
		if _, err := Check(allow, path, base, h); err == nil {
			t.Errorf("%s: must be refused", name)
		}
	}
	if _, err := Check(rules(t, "enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [paste]\n"), path, base, head("memory: 256Mi   #", "memory: 384Mi   #")); err == nil {
		t.Error("namespace not in rule must be refused")
	}
	if _, err := Check(rules(t, "enabled: false\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n"), path, base, head("memory: 256Mi   #", "memory: 384Mi   #")); err == nil {
		t.Error("disabled rules must be refused")
	}
}

func TestCheckShortKeyNoPanic(t *testing.T) {
	r := rules(t, "enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [x]\n")
	base := []byte("kind: Deployment\nmetadata:\n  name: d\nspec:\n  template:\n    spec:\n      a:\n        b: 1\n")
	if _, err := Check(r, "services/x/d.yaml", base, []byte(strings.Replace(string(base), "b: 1", "b: 2", 1))); err == nil {
		t.Error("must be refused")
	}
	base = []byte("kind: Deployment\nmetadata:\n  name: d\nspec:\n  template:\n    spec:\n      a: 1\n")
	if _, err := Check(r, "services/x/d.yaml", base, []byte(strings.Replace(string(base), "a: 1", "a: 2", 1))); err == nil {
		t.Error("must be refused")
	}
}

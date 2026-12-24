package fix

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"

	"go.yaml.in/yaml/v3"
)

// DefaultCeilingMi is the raise-memory ceiling when no rule sets one (2Gi).
const DefaultCeilingMi = 2048

// Rule pre-approves one fix kind in some namespaces.
type Rule struct {
	Fix        Kind     `yaml:"fix"`
	Namespaces []string `yaml:"namespaces"`
	Ceiling    string   `yaml:"ceiling"`
}

// Rules is services/warden/fix-rules.yaml. Merging it is the advance approval.
type Rules struct {
	Enabled bool   `yaml:"enabled"`
	Rules   []Rule `yaml:"rules"`
}

// ParseRules reads the rules file strictly: unknown keys, unknown kinds and
// bad ceilings are errors, so a typo never widens what runs on its own.
func ParseRules(b []byte) (Rules, error) {
	var r Rules
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&r); err != nil && !errors.Is(err, io.EOF) {
		return Rules{}, fmt.Errorf("fix rules: %w", err)
	}
	for i, rule := range r.Rules {
		if rule.Fix != RaiseMemory && rule.Fix != RevertImage {
			return Rules{}, fmt.Errorf("fix rules: rule %d: unknown fix %q", i+1, rule.Fix)
		}
		if rule.Ceiling != "" {
			if _, err := ParseMi(rule.Ceiling); err != nil {
				return Rules{}, fmt.Errorf("fix rules: rule %d: %w", i+1, err)
			}
		}
	}
	return r, nil
}

// Match returns the first enabled rule for kind k in namespace ns.
func (r Rules) Match(k Kind, ns string) (Rule, bool) {
	if !r.Enabled {
		return Rule{}, false
	}
	for _, rule := range r.Rules {
		if rule.Fix == k && slices.Contains(rule.Namespaces, ns) {
			return rule, true
		}
	}
	return Rule{}, false
}

// CeilingMi is the rule's ceiling in MiB, or def when it sets none.
func (r Rule) CeilingMi(def int64) int64 {
	if r.Ceiling == "" {
		return def
	}
	n, err := ParseMi(r.Ceiling)
	if err != nil {
		return def // ParseRules already refused it
	}
	return n
}

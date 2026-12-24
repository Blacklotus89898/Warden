package fix

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// documents decodes every YAML document in src.
func documents(src []byte) ([]*yaml.Node, error) {
	d := yaml.NewDecoder(bytes.NewReader(src))
	var out []*yaml.Node
	for {
		var n yaml.Node
		err := d.Decode(&n)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if len(n.Content) == 1 && n.Content[0].Kind == yaml.MappingNode {
			out = append(out, n.Content[0])
		} else {
			out = append(out, nil) // keeps document positions aligned
		}
	}
}

func get(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func scalar(m *yaml.Node, keys ...string) string {
	for _, k := range keys {
		m = get(m, k)
	}
	if m == nil || m.Kind != yaml.ScalarNode {
		return ""
	}
	return m.Value
}

// folderNamespace is <ns> in services/<ns>/..., the namespace Argo CD gives
// a manifest that does not set one.
func folderNamespace(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 2 {
		return parts[1]
	}
	return ""
}

func docNamespace(doc *yaml.Node, path string) string {
	if ns := scalar(doc, "metadata", "namespace"); ns != "" {
		return ns
	}
	return folderNamespace(path)
}

// Locate finds the one file defining kind/name in namespace ns. Files that
// do not parse are skipped; zero or several matches is an error.
func Locate(files map[string][]byte, kind, ns, name string) (string, error) {
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var found []string
	for _, p := range paths {
		docs, err := documents(files[p])
		if err != nil {
			continue
		}
		for _, d := range docs {
			if d != nil && scalar(d, "kind") == kind && scalar(d, "metadata", "name") == name && docNamespace(d, p) == ns {
				found = append(found, p)
			}
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", fmt.Errorf("no plain manifest defines %s %s/%s", kind, ns, name)
	default:
		return "", fmt.Errorf("%s %s/%s is defined in %d places (%s)", kind, ns, name, len(found), strings.Join(found, ", "))
	}
}

// Edit changes the proposal's one value in src and nothing else.
func Edit(src []byte, p Proposal) ([]byte, error) {
	docs, err := documents(src)
	if err != nil {
		return nil, fmt.Errorf("cannot parse manifest: %w", err)
	}
	var doc *yaml.Node
	for _, d := range docs {
		if d != nil && scalar(d, "kind") == p.WorkloadKind && scalar(d, "metadata", "name") == p.Workload {
			if doc != nil {
				return nil, fmt.Errorf("%s %s appears twice in the file", p.WorkloadKind, p.Workload)
			}
			doc = d
		}
	}
	if doc == nil {
		return nil, fmt.Errorf("%s %s not in the file", p.WorkloadKind, p.Workload)
	}
	v, err := target(doc, p.Container, p.Kind)
	if err != nil {
		return nil, err
	}
	if !sameValue(p.Kind, v.Value, p.Old) {
		return nil, fmt.Errorf("the file has %q, not %q: changed since the alert", v.Value, p.Old)
	}
	return splice(src, v, p.New)
}

func sameValue(k Kind, a, b string) bool {
	if k == RaiseMemory {
		x, err1 := ParseMi(a)
		y, err2 := ParseMi(b)
		return err1 == nil && err2 == nil && x == y
	}
	return a == b
}

// target walks spec.template.spec.containers[name=c] to the value a fix kind
// changes. Flow style, anchors and aliases on the way are refused.
func target(doc *yaml.Node, c string, k Kind) (*yaml.Node, error) {
	cs := get(get(get(get(doc, "spec"), "template"), "spec"), "containers")
	if cs == nil || cs.Kind != yaml.SequenceNode {
		return nil, errors.New("no containers list in the manifest")
	}
	var cont *yaml.Node
	for _, n := range cs.Content {
		if scalar(n, "name") == c {
			cont = n
		}
	}
	if cont == nil {
		return nil, fmt.Errorf("container %s not in the manifest", c)
	}
	chain := []*yaml.Node{cs, cont}
	var v *yaml.Node
	if k == RevertImage {
		v = get(cont, "image")
	} else {
		r := get(cont, "resources")
		l := get(r, "limits")
		chain = append(chain, r, l)
		v = get(l, "memory")
	}
	if v == nil || v.Kind != yaml.ScalarNode {
		return nil, fmt.Errorf("container %s has no %s value to change", c, field(k))
	}
	for _, n := range append(chain, v) {
		if n == nil || n.Kind == yaml.AliasNode || n.Anchor != "" || n.Style&yaml.FlowStyle != 0 {
			return nil, errors.New("cannot edit safely (flow style, anchor or alias)")
		}
	}
	return v, nil
}

func field(k Kind) string {
	if k == RevertImage {
		return "image"
	}
	return "memory limit"
}

var plainValue = regexp.MustCompile(`^[A-Za-z0-9._:/@+-]+$`)

// splice replaces the bytes of scalar v (located by line and column) with
// val, keeping its quotes, comment and every other byte.
func splice(src []byte, v *yaml.Node, val string) ([]byte, error) {
	if !plainValue.MatchString(val) {
		return nil, fmt.Errorf("new value %q is not a plain value", val)
	}
	start := 0
	for line := 1; line < v.Line; line++ {
		i := bytes.IndexByte(src[start:], '\n')
		if i < 0 {
			return nil, errors.New("value position not found")
		}
		start += i + 1
	}
	end := bytes.IndexByte(src[start:], '\n')
	if end < 0 {
		end = len(src) - start
	}
	line := src[start : start+end]
	col := len(string([]rune(string(line))[:min(v.Column-1, len([]rune(string(line))))]))
	rest := line[col:]
	var from, to int // value bytes within rest
	switch {
	case len(rest) > 0 && (rest[0] == '"' || rest[0] == '\''):
		q := rest[0]
		i := bytes.IndexByte(rest[1:], q)
		if i < 0 {
			return nil, errors.New("cannot edit safely (multi-line quoted value)")
		}
		from, to = 1, 1+i
		if bytes.ContainsAny(rest[from:to], `\'"`) {
			return nil, errors.New("cannot edit safely (escaped quoted value)")
		}
	default:
		to = len(rest)
		if i := bytes.Index(rest, []byte(" #")); i >= 0 {
			to = i
		}
		for to > 0 && (rest[to-1] == ' ' || rest[to-1] == '\t' || rest[to-1] == '\r') {
			to--
		}
	}
	if string(rest[from:to]) != v.Value {
		return nil, errors.New("cannot edit safely (value not found where the parser put it)")
	}
	at := start + col
	out := make([]byte, 0, len(src)+len(val))
	out = append(out, src[:at+from]...)
	out = append(out, val...)
	out = append(out, src[at+to:]...)
	return out, nil
}

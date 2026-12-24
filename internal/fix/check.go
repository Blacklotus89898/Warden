package fix

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type change struct {
	doc        *yaml.Node
	path       []string
	old, new   *yaml.Node
	containerN *yaml.Node
}

// Check re-derives a fix from a PR's one-file diff and decides whether the
// rules pre-approve it. The Homelab workflow runs it (cmd/warden-fixcheck)
// before it turns on auto-merge, so approval does not rest on Warden alone.
func Check(r Rules, path string, base, head []byte) (Proposal, error) {
	if bytes.Equal(base, head) {
		return Proposal{}, errors.New("no change")
	}
	bd, err := documents(base)
	if err != nil {
		return Proposal{}, fmt.Errorf("base: %w", err)
	}
	hd, err := documents(head)
	if err != nil {
		return Proposal{}, fmt.Errorf("head: %w", err)
	}
	if len(bd) != len(hd) {
		return Proposal{}, errors.New("documents added or removed")
	}
	var cs []change
	for i := range bd {
		if err := diff(bd[i], hd[i], nil, &cs, bd[i]); err != nil {
			return Proposal{}, err
		}
	}
	if len(cs) != 1 {
		return Proposal{}, fmt.Errorf("%d values changed, want exactly 1", len(cs))
	}
	c := cs[0]
	kind, ok := kindOf(c.path)
	if !ok {
		return Proposal{}, fmt.Errorf("changed value %v is not a container image or memory limit", c.path)
	}
	if out, err := splice(base, c.old, c.new.Value); err != nil || !bytes.Equal(out, head) {
		return Proposal{}, errors.New("bytes outside the one value changed")
	}
	p := Proposal{Kind: kind, Namespace: docNamespace(c.doc, path), WorkloadKind: scalar(c.doc, "kind"),
		Workload: scalar(c.doc, "metadata", "name"), Container: scalar(c.containerN, "name"), Old: c.old.Value, New: c.new.Value, File: path}
	if p.WorkloadKind != "Deployment" && p.WorkloadKind != "StatefulSet" {
		return Proposal{}, fmt.Errorf("%s is not a Deployment or StatefulSet", p.WorkloadKind)
	}
	if kind == RevertImage && p.WorkloadKind != "Deployment" {
		return Proposal{}, errors.New("revert-image is for Deployments only")
	}
	// Warden edits only services/<namespace>/ (never an overlay), and a
	// revert stays in the same image repository.
	if !strings.HasPrefix(path, CheckFolder) || strings.Count(path, "/") < 2 {
		return Proposal{}, fmt.Errorf("path %s is not under %s<namespace>/", path, CheckFolder)
	}
	if kind == RevertImage && imageRepo(p.Old) != imageRepo(p.New) {
		return Proposal{}, fmt.Errorf("image %s is not from the same repository as %s", p.New, p.Old)
	}
	rule, ok := r.Match(kind, p.Namespace)
	if !ok {
		return Proposal{}, fmt.Errorf("no enabled rule pre-approves %s in namespace %s", kind, p.Namespace)
	}
	if kind == RaiseMemory {
		o, err1 := ParseMi(p.Old)
		n, err2 := ParseMi(p.New)
		if err1 != nil || err2 != nil {
			return Proposal{}, errors.New("memory value not understood")
		}
		if n <= o {
			return Proposal{}, fmt.Errorf("memory %s → %s is not a raise", p.Old, p.New)
		}
		if ceil := rule.CeilingMi(DefaultCeilingMi); n > ceil {
			return Proposal{}, fmt.Errorf("memory %s is above the ceiling %s", p.New, FormatMi(ceil))
		}
	}
	return p, nil
}

func diff(a, b *yaml.Node, path []string, out *[]change, doc *yaml.Node) error {
	if a == nil || b == nil {
		if a != b {
			return errors.New("document structure changed")
		}
		return nil
	}
	if a.Kind != b.Kind || len(a.Content) != len(b.Content) || a.Tag != b.Tag {
		return fmt.Errorf("structure changed at %v", path)
	}
	switch a.Kind {
	case yaml.ScalarNode:
		if a.Value != b.Value {
			*out = append(*out, change{doc: doc, path: path, old: a, new: b, containerN: containerAt(doc, path)})
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(a.Content); i += 2 {
			if a.Content[i].Value != b.Content[i].Value {
				return fmt.Errorf("key changed at %v", path)
			}
			if err := diff(a.Content[i+1], b.Content[i+1], append(append([]string{}, path...), a.Content[i].Value), out, doc); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		for i := range a.Content {
			if err := diff(a.Content[i], b.Content[i], append(append([]string{}, path...), "["+strconv.Itoa(i)+"]"), out, doc); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported node at %v", path)
	}
	return nil
}

func kindOf(p []string) (Kind, bool) {
	pre := []string{"spec", "template", "spec", "containers"}
	if len(p) < 6 {
		return "", false
	}
	for i, s := range pre {
		if p[i] != s {
			return "", false
		}
	}
	rest := p[5:]
	switch {
	case len(rest) == 1 && rest[0] == "image":
		return RevertImage, true
	case len(rest) == 3 && rest[0] == "resources" && rest[1] == "limits" && rest[2] == "memory":
		return RaiseMemory, true
	}
	return "", false
}

func containerAt(doc *yaml.Node, p []string) *yaml.Node {
	if len(p) < 5 || len(p[4]) < 3 || p[4][0] != '[' {
		return nil
	}
	i, err := strconv.Atoi(p[4][1 : len(p[4])-1])
	cs := get(get(get(get(doc, "spec"), "template"), "spec"), "containers")
	if err != nil || cs == nil || i >= len(cs.Content) {
		return nil
	}
	return cs.Content[i]
}

// CheckFolder is the only folder a pre-approved fix may change.
const CheckFolder = "services/"

// imageRepo is an image reference without its tag or digest.
func imageRepo(ref string) string {
	if i := strings.Index(ref, "@"); i >= 0 {
		ref = ref[:i]
	}
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		ref = ref[:i]
	}
	return ref
}

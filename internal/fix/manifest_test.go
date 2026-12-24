package fix

import (
	"bytes"
	"strings"
	"testing"
)

const linkdingYAML = `# linkding: bookmarks
apiVersion: v1
kind: Service
metadata:
  name: linkding
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: linkding
  namespace: linkding
spec:
  template:
    spec:
      containers:
        - name: app
          image: "sissbruecker/linkding:1.31.0" # renovate pins this
          resources:
            requests:
              memory: 128Mi
            limits:
              memory: 256Mi   # raised after the 2026-11 import
        - name: proxy
          image: envoy:1
          resources:
            limits:
              memory: 256Mi
`

func memProposal() Proposal {
	return Proposal{Kind: RaiseMemory, Namespace: "linkding", WorkloadKind: "Deployment", Workload: "linkding", Container: "app", Old: "256Mi", New: "384Mi"}
}

func TestEditKeepsEveryOtherByte(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		src := []byte(strings.ReplaceAll(linkdingYAML, "\n", eol))
		got, err := Edit(src, memProposal())
		if err != nil {
			t.Fatalf("eol %q: %v", eol, err)
		}
		want := bytes.Replace(src, []byte("memory: 256Mi   # raised"), []byte("memory: 384Mi   # raised"), 1)
		if !bytes.Equal(got, want) {
			t.Errorf("eol %q: got\n%s", eol, got)
		}
		img := Proposal{Kind: RevertImage, WorkloadKind: "Deployment", Workload: "linkding", Container: "app", Old: "sissbruecker/linkding:1.31.0", New: "sissbruecker/linkding:1.30.2@sha256:abc"}
		got, err = Edit(src, img)
		if err != nil {
			t.Fatal(err)
		}
		want = bytes.Replace(src, []byte(`"sissbruecker/linkding:1.31.0"`), []byte(`"sissbruecker/linkding:1.30.2@sha256:abc"`), 1)
		if !bytes.Equal(got, want) {
			t.Errorf("image edit: got\n%s", got)
		}
	}
}

func TestEditRefuses(t *testing.T) {
	cases := map[string]struct {
		src string
		p   Proposal
	}{
		"flow style":        {strings.Replace(linkdingYAML, "limits:\n              memory: 256Mi   # raised after the 2026-11 import", "limits: {memory: 256Mi}", 1), memProposal()},
		"old differs":       {linkdingYAML, Proposal{Kind: RaiseMemory, WorkloadKind: "Deployment", Workload: "linkding", Container: "app", Old: "512Mi", New: "768Mi"}},
		"container missing": {linkdingYAML, Proposal{Kind: RaiseMemory, WorkloadKind: "Deployment", Workload: "linkding", Container: "web", Old: "256Mi", New: "384Mi"}},
		"limit missing":     {strings.Replace(linkdingYAML, "            limits:\n              memory: 256Mi   # raised after the 2026-11 import\n", "", 1), memProposal()},
		"workload missing":  {linkdingYAML, Proposal{Kind: RaiseMemory, WorkloadKind: "StatefulSet", Workload: "linkding", Container: "app", Old: "256Mi", New: "384Mi"}},
		"anchor":            {strings.Replace(linkdingYAML, "memory: 256Mi   # raised after the 2026-11 import", "memory: &m 256Mi", 1), memProposal()},
	}
	for name, c := range cases {
		if got, err := Edit([]byte(c.src), c.p); err == nil || got != nil {
			t.Errorf("%s: want refusal, got %v / %s", name, err, got)
		}
	}
}

func TestLocate(t *testing.T) {
	noNS := strings.Replace(linkdingYAML, "  namespace: linkding\n", "", 1)
	files := map[string][]byte{"services/linkding/deployment.yaml": []byte(noNS), "services/paste/deployment.yaml": []byte("kind: Deployment\nmetadata:\n  name: paste\n")}
	if got, err := Locate(files, "Deployment", "linkding", "linkding"); err != nil || got != "services/linkding/deployment.yaml" {
		t.Errorf("folder namespace: %q %v", got, err)
	}
	if _, err := Locate(files, "Deployment", "other", "linkding"); err == nil {
		t.Error("wrong namespace must not match")
	}
	files["services/linkding/copy.yaml"] = []byte(linkdingYAML)
	if _, err := Locate(files, "Deployment", "linkding", "linkding"); err == nil {
		t.Error("two matches must fail")
	}
	if _, err := Locate(map[string][]byte{"services/x/bad.yaml": []byte("kind: [")}, "Deployment", "x", "y"); err == nil {
		t.Error("no match must fail")
	}
}

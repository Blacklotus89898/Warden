package demo

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/Blacklotus89898/Warden/internal/gh"
)

// demoManifest is linkding's manifest in the fake GitOps repo: the image the
// story's rollout brought and the limit its pod was OOM-killed at.
const demoManifest = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: linkding
  namespace: linkding
spec:
  template:
    spec:
      containers:
        - name: linkding
          image: ghcr.io/example/linkding:1.36.0
          resources:
            limits:
              memory: 256Mi
`

// demoRules pre-approves memory raises in linkding; image reverts need a person.
const demoRules = `enabled: true
rules:
  - fix: raise-memory
    namespaces: [linkding]
    ceiling: 1Gi
`

// GitHub is a fake GitOps repo for the demo: fix PRs open against it and stay
// open. Nothing leaves the process.
type GitHub struct {
	mu  sync.Mutex
	prs int
}

func (g *GitHub) Tree(context.Context, string) ([]string, error) {
	return []string{"services/linkding/deployment.yaml", "services/warden/fix-rules.yaml"}, nil
}

func (g *GitHub) File(_ context.Context, path, _ string) ([]byte, string, error) {
	switch path {
	case "services/linkding/deployment.yaml":
		return []byte(demoManifest), "sha-demo", nil
	case "services/warden/fix-rules.yaml":
		return []byte(demoRules), "sha-rules", nil
	}
	return nil, "", fmt.Errorf("github: GET %s: 404 Not Found", path)
}

func (g *GitHub) Ref(context.Context, string) (string, error) { return "0000000demo", nil }
func (g *GitHub) CreateBranch(_ context.Context, name, _ string) error {
	if !strings.HasPrefix(name, "warden/") {
		return fmt.Errorf("demo: branch %q", name)
	}
	return nil
}
func (g *GitHub) PutFile(context.Context, string, string, []byte, string, string) error { return nil }

func (g *GitHub) OpenPR(context.Context, string, string, string, string) (int, string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.prs++
	n := 100 + g.prs
	return n, fmt.Sprintf("https://github.com/example/homelab/pull/%d", n), nil
}

func (g *GitHub) AddLabels(context.Context, int, ...string) error { return nil }
func (g *GitHub) Comment(context.Context, int, string) error      { return nil }
func (g *GitHub) PR(context.Context, int) (gh.PRState, error)     { return gh.PRState{State: "open"}, nil }

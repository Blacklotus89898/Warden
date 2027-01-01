package demo

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/alert"
	"github.com/Blacklotus89898/Warden/internal/console"
	"github.com/Blacklotus89898/Warden/internal/fix"
	"github.com/Blacklotus89898/Warden/internal/fixer"
	"github.com/Blacklotus89898/Warden/internal/investigate"
	"github.com/Blacklotus89898/Warden/internal/journal"
	"github.com/Blacklotus89898/Warden/internal/services"
	"github.com/Blacklotus89898/Warden/internal/setup"
	"github.com/Blacklotus89898/Warden/internal/statusmap"
)

// The demo must keep answering every read the pages make, without errors,
// and still tell its story; this fails when a page starts reading something
// the fixture doesn't serve.
func TestDemoServesEveryPage(t *testing.T) {
	ctx := context.Background()
	src := New(time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC))

	m, err := (&statusmap.Builder{Kube: src, Metrics: src}).Build(ctx)
	if err != nil || len(m.Errors) != 0 {
		t.Fatalf("map: %v %v", err, m.Errors)
	}

	sb := &services.Builder{Kube: src, Metrics: src, Kuma: src, MonitorNS: MonitorNS, Now: func() time.Time { return src.Now }}
	v, err := sb.Build(ctx)
	if err != nil || len(v.Errors) != 0 {
		t.Fatalf("services: %v %v", err, v.Errors)
	}
	red := map[string]bool{}
	for _, s := range v.Services {
		red[s.Namespace] = s.Status == "red"
		if s.Signals.Memory == nil {
			t.Errorf("%s: no memory signal", s.Namespace)
		}
	}
	if !red["linkding"] || !red["tulip"] || red["kavita"] {
		t.Errorf("story: want linkding and tulip red, kavita not: %v", red)
	}
	for _, rng := range []string{"6h", "24h", "7d", "30d"} {
		h, err := sb.History(ctx, rng)
		if err != nil || len(h.Errors) != 0 || h.Series["kavita"]["latency"] == nil {
			t.Fatalf("history %s: %v %v", rng, err, h)
		}
	}

	for _, ck := range setup.Run(ctx, setup.Inputs{Kube: src, Metrics: src, MetricsURL: "demo", Now: src.Now}) {
		if (ck.Name == "kubernetes" || ck.Name == "argocd" || ck.Name == "metrics") && ck.Status != setup.OK {
			t.Errorf("setup %s: %s %q", ck.Name, ck.Status, ck.Detail)
		}
	}

	c := &console.Console{Kube: src, Metrics: src, Now: func() time.Time { return src.Now }}
	tl, err := c.Timeline(ctx, "linkding", src.Now.Add(-24*time.Hour))
	if err != nil || len(tl.Errors) != 0 || len(tl.Entries) < 5 {
		t.Fatalf("timeline: %v %+v", err, tl)
	}
	for rng := range console.Ranges {
		tr, err := c.Traffic(ctx, "linkding", rng)
		if err != nil || len(tr.Errors) != 0 || len(tr.Series["requests"]) == 0 {
			t.Fatalf("traffic %s: %v %+v", rng, err, tr)
		}
	}
	b, err := c.Blast(ctx, "linkding")
	if err != nil || len(b.Errors) != 0 || len(b.Callers) == 0 {
		t.Fatalf("blast: %v %+v", err, b)
	}
}

func TestWriteKB(t *testing.T) {
	root, err := WriteKB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"runbooks/k8s-oomkilled.md", "runbooks/k8s-crashloopbackoff.md", "solutions/golden-signals.md"} {
		if _, err := os.Stat(filepath.Join(root, p)); err != nil {
			t.Error(err)
		}
	}
}

// The demo story's rollout and its unavailable Deployment show in a
// linkding investigation (What changed + Checks cards).
func TestDemoInvestigationHasChangesAndFindings(t *testing.T) {
	now := time.Date(2026, 11, 24, 14, 0, 0, 0, time.UTC)
	src := New(now)
	iv := &investigate.Investigator{Kube: src, Metrics: src, Now: func() time.Time { return now }}
	b := iv.Run(context.Background(), "inv_demo", alert.Alert{Status: "firing", StartsAt: now,
		Labels: map[string]string{"alertname": "KubePodCrashLooping", "namespace": "linkding"}})
	if b.Errors["changes"] != "" || b.Errors["checks"] != "" {
		t.Fatalf("errors %v", b.Errors)
	}
	if len(b.Changes) == 0 || !strings.Contains(b.Changes[0].Text, "linkding:1.35.0 → ") {
		t.Errorf("changes = %+v", b.Changes)
	}
	if len(b.Findings) != 1 || b.Findings[0].Rule != "deployment-unavailable" {
		t.Errorf("findings = %+v", b.Findings)
	}
	if len(b.Fixes) != 2 || b.Fixes[0].Kind != fix.RaiseMemory || b.Fixes[0].New != "384Mi" || b.Fixes[1].Kind != fix.RevertImage || b.Fixes[1].New != "ghcr.io/example/linkding:1.35.0" {
		t.Errorf("fixes = %+v", b.Fixes)
	}
}

// The demo's fake GitHub lets the fixer open both PRs without a token.
func TestDemoGitHubOpensPRs(t *testing.T) {
	now := time.Date(2026, 11, 24, 14, 0, 0, 0, time.UTC)
	src := New(now)
	iv := &investigate.Investigator{Kube: src, Metrics: src, Now: func() time.Time { return now }}
	b := iv.Run(context.Background(), "inv_demo", alert.Alert{Status: "firing", StartsAt: now,
		Labels: map[string]string{"alertname": "KubePodCrashLooping", "namespace": "linkding"}})
	j, err := journal.Open(context.Background(), filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	f := &fixer.Fixer{GH: &GitHub{}, J: j, Send: true, On: true, Base: "main", Folders: []string{"services/"}, RulesPath: "services/warden/fix-rules.yaml", Now: func() time.Time { return now }}
	got := f.Handle(context.Background(), b.ID, b.Fixes)
	if len(got) != 2 || got[0].State != fix.StatePreApproved || got[1].State != fix.StateOpen || got[0].PR == 0 || got[1].PR == got[0].PR {
		t.Errorf("got %+v", got)
	}
}

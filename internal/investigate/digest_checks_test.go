package investigate

import (
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/fix"
)

func TestDigestShowsChecksAndLastChange(t *testing.T) {
	b := &Bundle{ID: "inv_d", Namespace: "petal",
		Findings: []Finding{
			{Rule: "service-no-endpoints", Object: "Service/petal", Message: "Service petal selects pods but has no ready endpoints"},
			{Rule: "pvc-pending", Object: "PersistentVolumeClaim/data", Message: "PersistentVolumeClaim data Pending for 12m"},
			{Rule: "job-failed", Object: "Job/backup", Message: "Job backup failed: BackoffLimitExceeded"},
		},
		Changes: []ChangeLine{
			{At: now.Add(-time.Hour), Kind: "rollout", Text: "Deployment petal rolled out revision 7 (no image change)"},
			{At: now.Add(-2 * time.Hour), Kind: "sync", Text: "Argo CD synced petal to abcdef1"},
		}}
	_, body := b.Digest()
	want := "\nChecks:\n" +
		"• service-no-endpoints Service/petal: Service petal selects pods but has no ready endpoints\n" +
		"• pvc-pending PersistentVolumeClaim/data: PersistentVolumeClaim data Pending for 12m\n" +
		"   … 1 more\n" +
		"\nLast change: 14:00 Deployment petal rolled out revision 7 (no image change)\n"
	if !strings.Contains(body, want) {
		t.Fatalf("digest:\n%s", body)
	}
	if strings.Contains(body, "abcdef1") {
		t.Error("only the newest change belongs in the digest")
	}
}

func TestDigestNoChecksNoSection(t *testing.T) {
	_, body := (&Bundle{ID: "inv_e", Namespace: "petal"}).Digest()
	if strings.Contains(body, "Checks:") || strings.Contains(body, "Last change:") {
		t.Fatalf("digest:\n%s", body)
	}
}

func TestDigestSuggestedFix(t *testing.T) {
	b := &Bundle{ID: "inv_1", Namespace: "linkding", Fixes: []fix.Proposal{
		{Kind: fix.RaiseMemory, Namespace: "linkding", Workload: "linkding", Container: "app", Old: "256Mi", New: "384Mi", State: fix.StateOpen, PR: 12},
		{Kind: fix.RevertImage, Namespace: "linkding", Workload: "linkding", Container: "app", Old: "a", New: "b", State: fix.StateOpen, PR: 13},
	}}
	_, body := b.Digest()
	if !strings.Contains(body, "Suggested fix: raise-memory linkding/linkding app 256Mi → 384Mi (waiting for you, PR #12)") {
		t.Errorf("body:\n%s", body)
	}
	if strings.Contains(body, "revert-image") {
		t.Error("at most one fix line")
	}
	b.Fixes[0].State, b.Fixes[0].PR = fix.StatePreApproved, 0
	if _, body = b.Digest(); !strings.Contains(body, "(pre-approved, merges when checks pass)") {
		t.Errorf("pre-approved words:\n%s", body)
	}
	b.Fixes[0].State, b.Fixes[0].Note = fix.StateTextOnly, "no plain manifest: apply by hand"
	if _, body = b.Digest(); !strings.Contains(body, "(apply by hand)") {
		t.Errorf("text-only words:\n%s", body)
	}
	b.Fixes[0].State, b.Fixes[0].Note = fix.StateBlocked, "daily cap of 5 fix PRs reached"
	if _, body = b.Digest(); !strings.Contains(body, "(daily cap of 5 fix PRs reached)") {
		t.Errorf("blocked words:\n%s", body)
	}
	b.Fixes = nil
	if _, body = b.Digest(); strings.Contains(body, "Suggested fix") {
		t.Error("no fixes, no line")
	}
}

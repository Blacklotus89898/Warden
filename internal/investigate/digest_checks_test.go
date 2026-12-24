package investigate

import (
	"strings"
	"testing"
	"time"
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

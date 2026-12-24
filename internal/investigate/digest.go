package investigate

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Blacklotus89898/Warden/internal/fix"
	"github.com/Blacklotus89898/Warden/internal/redact"
)

// DigestLimit keeps a push readable (ntfy's message limit is 4096 bytes).
const DigestLimit = 3500

// Digest is the phone-sized summary of a bundle: findings first, at most a
// few log lines, everything redacted. The full bundle stays in the journal.
func (b *Bundle) Digest() (title, body string) {
	a := b.Alert
	scope := b.Namespace
	if scope == "" {
		scope = "cluster"
	}
	title = fmt.Sprintf("Warden: %s (%s)", a.Name(), scope)
	var w strings.Builder
	line := func(f string, args ...any) { fmt.Fprintf(&w, f+"\n", args...) }

	if s := a.Annotations["summary"]; s != "" {
		line("%s", redact.Truncate(redact.String(s), 200))
	}
	if b.Door != "" && b.Namespace != "" {
		line("Front door %s → namespace %s", b.Door, b.Namespace)
	}
	if len(b.Pods) > 0 {
		line("\nPods:")
		for _, p := range b.Pods {
			state := p.Phase
			if !p.Ready {
				state += ", not ready"
			}
			line("• %s — %s, %d restarts%s", p.Name, state, p.Restarts, nodeSuffix(p.Node))
			for _, pr := range p.Problems {
				line("   %s", pr)
			}
		}
	}
	if len(b.Findings) > 0 {
		line("\nChecks:")
		for i, f := range b.Findings {
			if i == 2 {
				break
			}
			line("• %s %s: %s", f.Rule, f.Object, redact.Truncate(f.Message, 160))
		}
		if n := len(b.Findings) + b.FindingsMore - 2; n > 0 {
			line("   … %d more", n)
		}
	}
	if len(b.Changes) > 0 {
		c := b.Changes[0]
		line("\nLast change: %s %s", c.At.UTC().Format("15:04"), redact.Truncate(c.Text, 160))
	}
	if len(b.Fixes) > 0 {
		p := b.Fixes[0]
		line("\nSuggested fix: %s %s/%s %s %s → %s (%s)", p.Kind, p.Namespace, p.Workload, p.Container,
			redact.Truncate(p.Old, 80), redact.Truncate(p.New, 80), fixStatus(p))
	}
	if len(b.Events) > 0 {
		line("\nWarning events (2h):")
		for i, e := range b.Events {
			if i == 4 {
				line("   … %d more", len(b.Events)-4)
				break
			}
			line("• %s %s ×%d: %s", e.Object, e.Reason, e.Count, redact.Truncate(e.Message, 140))
		}
	}
	for _, ap := range b.Apps {
		if ap.Sync == "Synced" && ap.Health == "Healthy" {
			line("\nArgoCD %s: Synced/Healthy", ap.Name)
			continue
		}
		line("\nArgoCD %s: %s/%s %s", ap.Name, ap.Sync, ap.Health, ap.Message)
		for _, c := range ap.Conditions {
			line("   %s", redact.Truncate(c, 160))
		}
	}
	for _, n := range b.Nodes {
		st := "Ready"
		if !n.Ready {
			st = "NotReady"
		}
		if n.Cordoned {
			st += ", cordoned"
		}
		if len(n.Pressure) > 0 {
			st += ", " + strings.Join(n.Pressure, ",")
		}
		line("\nNode %s: %s", n.Name, st)
	}
	if b.Expr != "" {
		if len(b.Metric) == 0 {
			line("\nAlert expr now: no series (condition cleared?)")
		} else {
			line("\nAlert expr now: %d series, e.g. %s = %s", len(b.Metric), labelString(b.Metric[0].Labels), b.Metric[0].Value)
		}
	}
	if len(b.Pods) > 0 { // a few log lines of the first pod: the troubled one
		p := b.Pods[0]
		keys := make([]string, 0, len(p.Logs))
		for k := range p.Logs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			ls := p.Logs[k]
			if len(ls) > 5 {
				ls = ls[len(ls)-5:]
			}
			line("\nLogs %s/%s:", p.Name, k)
			for _, l := range ls {
				line("  %s", redact.Truncate(l, 160))
			}
		}
	}
	if b.Runbook != "" || len(b.KB) > 0 {
		line("\nKnowledge:")
		if b.Runbook != "" {
			line("• runbook: %s", b.Runbook)
		}
		for _, h := range b.KB {
			line("• %s — %s", h.Path, h.Heading)
		}
	}
	if len(b.Errors) > 0 {
		names := make([]string, 0, len(b.Errors))
		for k := range b.Errors {
			names = append(names, k)
		}
		sort.Strings(names)
		line("\n(incomplete: %s failed)", strings.Join(names, ", "))
	}
	skipped := make([]string, 0, len(b.Skipped))
	for k := range b.Skipped {
		skipped = append(skipped, k)
	}
	sort.Strings(skipped)
	for _, k := range skipped {
		line("Skipped: %s (%s)", k, b.Skipped[k])
	}
	line("\nBundle %s (%s)", b.ID, b.Duration)
	return title, redact.Truncate(w.String(), DigestLimit)
}

func nodeSuffix(n string) string {
	if n == "" {
		return ""
	}
	return " on " + n
}

func labelString(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		if k != "__name__" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+m[k])
	}
	s := "{" + strings.Join(parts, ",") + "}"
	return redact.Truncate(redact.String(s), 160)
}

// fixStatus is the digest's words for where a proposal stands.
func fixStatus(p fix.Proposal) string {
	pr := ""
	if p.PR > 0 {
		pr = fmt.Sprintf(", PR #%d", p.PR)
	}
	switch p.State {
	case fix.StateOpen:
		return "waiting for you" + pr
	case fix.StatePreApproved:
		return "pre-approved, merges when checks pass" + pr
	case fix.StateBlocked:
		return redact.Truncate(p.Note, 120)
	case fix.StateError:
		return "could not open the PR: see the evidence page"
	case fix.StateJournalOnly:
		return "journalled only"
	default:
		return "apply by hand"
	}
}

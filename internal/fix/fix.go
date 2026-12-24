// Package fix turns facts Warden already collected into fix proposals: a
// fixed rule, the facts it matched and a one-value change to one manifest.
// No model and no guessing (Homelab ADR 0011 amendment 2026-12-23 (2)).
package fix

// Kind names a fix rule.
type Kind string

// The fix rules. Adding one is an ADR change.
const (
	RaiseMemory Kind = "raise-memory"
	RevertImage Kind = "revert-image"
)

// Proposal states.
const (
	StateTextOnly       = "text-only"
	StateJournalOnly    = "journal-only"
	StateBlocked        = "blocked"
	StateOpen           = "open"
	StatePreApproved    = "pre-approved"
	StateMergedByPerson = "merged-by-person"
	StateMergedByRule   = "merged-by-rule"
	StateClosed         = "closed"
	StateError          = "error"
)

// Proposal is one suggested fix. Old and New are the one value that changes
// (a memory limit or an image).
type Proposal struct {
	Kind         Kind     `json:"kind"`
	Namespace    string   `json:"namespace"`
	WorkloadKind string   `json:"workload_kind"`
	Workload     string   `json:"workload"`
	Container    string   `json:"container"`
	Old          string   `json:"old"`
	New          string   `json:"new"`
	Facts        []string `json:"facts,omitempty"`
	File         string   `json:"file,omitempty"`
	State        string   `json:"state,omitempty"`
	Note         string   `json:"note,omitempty"`
	PR           int      `json:"pr,omitempty"`
	PRURL        string   `json:"pr_url,omitempty"`
	PreApproved  bool     `json:"pre_approved,omitempty"`
}

// Key identifies the thing a proposal fixes, for deduplication.
func (p Proposal) Key() string {
	return string(p.Kind) + "/" + p.Namespace + "/" + p.Workload
}

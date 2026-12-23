// Package creds reads the credentials inventory: which secrets exist, where
// they live, which services break without them, and when each one is due.
// The inventory holds names and dates only, never a secret value; Load
// refuses unknown fields so a value can't slip in under a new key.
//
// The file comes from the Homelab repo (a ConfigMap mounted into the pod,
// WARDEN_CREDENTIALS_FILE). Warden never reads Kubernetes secrets.
package creds

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

const day = "2006-01-02"

// Page is the calendar view, served at /console/credentials.
//
//go:embed credentials.html
var Page []byte

// Item is one credential as the inventory lists it.
type Item struct {
	Name     string   `json:"name"`              // e.g. tulip-ibkr-paper
	What     string   `json:"what"`              // what it is, in a few words
	Where    string   `json:"where"`             // where it is stored and managed
	Services []string `json:"services"`          // namespaces that break without it
	Created  string   `json:"created,omitempty"` // YYYY-MM-DD, last set
	Expires  string   `json:"expires,omitempty"` // YYYY-MM-DD, hard expiry if known
	Review   string   `json:"review,omitempty"`  // YYYY-MM-DD, check or rotate by, if no hard expiry
	Rotate   string   `json:"rotate,omitempty"`  // how to rotate
	Note     string   `json:"note,omitempty"`
}

// Entry is an item with its due date worked out.
type Entry struct {
	Item
	Due      string `json:"due"`                 // Expires, else Review, else ""
	DueKind  string `json:"due_kind"`            // "expires", "review" or "unknown"
	DaysLeft *int   `json:"days_left,omitempty"` // nil when there is no date
}

// Load reads and checks the inventory.
func Load(path string) ([]Item, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the path is Warden's own config (WARDEN_CREDS_FILE)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse decodes and checks an inventory.
func Parse(b []byte) ([]Item, error) {
	var f struct {
		Credentials []Item `json:"credentials"`
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("credentials inventory: %w", err)
	}
	seen := map[string]bool{}
	for _, it := range f.Credentials {
		if it.Name == "" {
			return nil, fmt.Errorf("credentials inventory: an entry has no name")
		}
		if seen[it.Name] {
			return nil, fmt.Errorf("credentials inventory: %s listed twice", it.Name)
		}
		seen[it.Name] = true
		for _, d := range []string{it.Created, it.Expires, it.Review} {
			if d == "" {
				continue
			}
			if _, err := time.Parse(day, d); err != nil {
				return nil, fmt.Errorf("credentials inventory: %s: date %q is not YYYY-MM-DD", it.Name, d)
			}
		}
	}
	return f.Credentials, nil
}

// Schedule works out each item's due date as of now, soonest first; items
// with no date come last, by name.
func Schedule(items []Item, now time.Time) []Entry {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	out := make([]Entry, 0, len(items))
	for _, it := range items {
		e := Entry{Item: it, DueKind: "unknown"}
		switch {
		case it.Expires != "":
			e.Due, e.DueKind = it.Expires, "expires"
		case it.Review != "":
			e.Due, e.DueKind = it.Review, "review"
		}
		if t, err := time.Parse(day, e.Due); err == nil {
			n := int(t.Sub(today).Hours() / 24)
			e.DaysLeft = &n
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.DaysLeft == nil) != (b.DaysLeft == nil) {
			return a.DaysLeft != nil
		}
		if a.DaysLeft != nil && *a.DaysLeft != *b.DaysLeft {
			return *a.DaysLeft < *b.DaysLeft
		}
		return a.Name < b.Name
	})
	return out
}

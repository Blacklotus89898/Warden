package creds

import (
	"strings"
	"testing"
	"time"
)

func TestScheduleOrdersByDueDate(t *testing.T) {
	items, err := Parse([]byte(`{"credentials":[
		{"name":"none","what":"x","where":"y","services":["a"]},
		{"name":"review","what":"x","where":"y","services":["a"],"review":"2027-01-10"},
		{"name":"hard","what":"x","where":"y","services":["b"],"expires":"2026-12-20","review":"2027-06-01"},
		{"name":"late","what":"x","where":"y","services":["c"],"expires":"2026-12-01"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got := Schedule(items, time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC))
	var names []string
	for _, e := range got {
		names = append(names, e.Name)
	}
	if strings.Join(names, ",") != "late,hard,review,none" {
		t.Fatalf("order %v", names)
	}
	if *got[0].DaysLeft != -8 || *got[1].DaysLeft != 11 || got[1].DueKind != "expires" || got[1].Due != "2026-12-20" {
		t.Errorf("late %+v hard %+v", got[0], got[1])
	}
	if got[2].DueKind != "review" || got[3].DaysLeft != nil || got[3].DueKind != "unknown" {
		t.Errorf("review %+v none %+v", got[2], got[3])
	}
}

// The inventory is names and dates: a field that could carry a value is refused.
func TestParseRefusesValuesAndBadDates(t *testing.T) {
	for _, in := range []string{
		`{"credentials":[{"name":"a","value":"hunter2"}]}`,
		`{"credentials":[{"name":"a","expires":"12/20/2026"}]}`,
		`{"credentials":[{"name":"a"},{"name":"a"}]}`,
		`{"credentials":[{"what":"no name"}]}`,
	} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("accepted %s", in)
		}
	}
}

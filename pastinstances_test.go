package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/schubydoo/claustrum/internal/rpc"
)

// pastEntry is one entry of a test retired.json, in the shape of the measured rows.
func pastEntry(n int, reason string, minutes int, at int64) map[string]any {
	return map[string]any{"instanceId": fmt.Sprintf("%032x", n), "reason": reason, "limitMinutes": minutes, "at": at}
}

func goodPast(n int) map[string]any { return pastEntry(n, pastReason, 15, int64(1000000+n)) }

func pastFile(t *testing.T, entries ...any) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"ended": entries})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func pastIDs(list []rpc.PastInstance) []string {
	ids := []string{}
	for _, p := range list {
		ids = append(ids, p.ID)
	}
	return ids
}

func hexIDs(ns ...int) []string {
	ids := []string{}
	for _, n := range ns {
		ids = append(ids, fmt.Sprintf("%032x", n))
	}
	return ids
}

// TestPastInstancesFilter follows 13047a51 (measured on Linux). Of 10 entries, the
// reason "other", limitMinutes 14 and 43201 and at 0 drop out. The 5 good ones stay, in
// the order of the file (that order is claustrum's own: the ids also rose with it).
func TestPastInstancesFilter(t *testing.T) {
	b := pastFile(t, goodPast(1), pastEntry(2, "other", 15, 1000002), goodPast(3), pastEntry(4, pastReason, 14, 1000004),
		goodPast(5), pastEntry(6, pastReason, 43201, 1000006), goodPast(7), pastEntry(8, pastReason, 15, 0), goodPast(9),
		pastEntry(10, "other", 15, 1000010))
	got := pastInstancesFrom(b)
	want := []rpc.PastInstance{}
	for _, n := range []int{1, 3, 5, 7, 9} {
		want = append(want, rpc.PastInstance{ID: fmt.Sprintf("%032x", n), Reason: pastReason, Minutes: 15, At: int64(1000000 + n)})
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pastInstancesFrom(ten entries) = %+v, want %+v", got, want)
	}
	// limitMinutes 43200 and 43199 pass, and at 1 passes (measured on Linux).
	if got := pastIDs(pastInstancesFrom(pastFile(t, pastEntry(1, pastReason, 43200, 1000001), pastEntry(2, pastReason, 43199, 1000002), pastEntry(3, pastReason, 15, 1)))); !reflect.DeepEqual(got, hexIDs(1, 2, 3)) {
		t.Errorf("limitMinutes 43200 and 43199 and at 1 give %v, want all kept", got)
	}
}

// TestPastInstancesLastEight follows 13047a51 (measured on Linux): of 12 good
// entries 8 show. That they are the last 8 by place is claustrum's own. A file of 8 shows all 8.
func TestPastInstancesLastEight(t *testing.T) {
	var all []any
	for n := 1; n <= 12; n++ {
		all = append(all, goodPast(n))
	}
	if got := pastIDs(pastInstancesFrom(pastFile(t, all...))); !reflect.DeepEqual(got, hexIDs(5, 6, 7, 8, 9, 10, 11, 12)) {
		t.Errorf("12 good entries give %v, want the last 8", got)
	}
	if got := pastIDs(pastInstancesFrom(pastFile(t, all[:8]...))); !reflect.DeepEqual(got, hexIDs(1, 2, 3, 4, 5, 6, 7, 8)) {
		t.Errorf("8 good entries give %v, want all 8", got)
	}
	// The cap counts the good entries only (measured on Linux).
	mixed := append([]any{pastEntry(99, "other", 15, 1)}, all[:8]...)
	mixed = append(mixed, pastEntry(98, "other", 15, 1))
	if got := pastIDs(pastInstancesFrom(pastFile(t, mixed...))); !reflect.DeepEqual(got, hexIDs(1, 2, 3, 4, 5, 6, 7, 8)) {
		t.Errorf("8 good among bad entries give %v, want the 8 good", got)
	}
}

// TestPastInstancesNoList covers the bodies that give no list. Garbage, an object with no
// ended, an empty file, two items of limitMinutes 1 and the three bad ids (a short, an
// upper-case and a non-hex id) are measured on Linux (13047a51). The rest are claustrum's
// own, not measured.
func TestPastInstancesNoList(t *testing.T) {
	cases := map[string]string{
		"garbage":       "garbage",
		"object":        `{"a": 1}`,
		"empty":         "",
		"top list":      `[{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15,"at":1}]`,
		"no good item":  `{"ended": [{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":1,"at":1},{"instanceId":"00000000000000000000000000000002","reason":"unattended_limit","limitMinutes":1,"at":2}]}`,
		"ended empty":   `{"ended": []}`,
		"ended null":    `{"ended": null}`,
		"ended object":  `{"ended": {}}`,
		"null":          "null",
		"key case":      `{"Ended": [{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15,"at":1}]}`,
		"upper hex":     `{"ended": [{"instanceId":"0000000000000000000000000000000A","reason":"unattended_limit","limitMinutes":15,"at":1}]}`,
		"not hex id":    `{"ended": [{"instanceId":"0000000000000000000000000000000g","reason":"unattended_limit","limitMinutes":15,"at":1}]}`,
		"short id":      `{"ended": [{"instanceId":"0000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15,"at":1}]}`,
		"float minutes": `{"ended": [{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15.5,"at":1}]}`,
		"text minutes":  `{"ended": [{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":"15","at":1}]}`,
		"no at":         `{"ended": [{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15}]}`,
		"member case":   `{"ended": [{"InstanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15,"at":1}]}`,
		"entry null":    `{"ended": [null]}`,
		"trailing":      `{"ended": [{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15,"at":1}]} x`,
	}
	for name, body := range cases {
		if got := pastInstancesFrom([]byte(body)); got != nil {
			t.Errorf("%s: pastInstancesFrom(%q) = %+v, want no list", name, body, got)
		}
	}
	// A control: the same entry with a good shape stays.
	good := `{"ended": [{"instanceId":"00000000000000000000000000000001","reason":"unattended_limit","limitMinutes":15,"at":1}]}`
	if got := pastIDs(pastInstancesFrom([]byte(good))); !reflect.DeepEqual(got, hexIDs(1)) {
		t.Errorf("the good control gives %v, want one entry", got)
	}
}

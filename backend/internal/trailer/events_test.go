package trailer

import "testing"

func TestLifecycleTransitions(t *testing.T) {
	for _, tc := range []struct {
		prior []string
		next  string
		ok    bool
	}{
		{nil, "OPEN", true}, {nil, "START", false}, {[]string{"OPEN"}, "START", true},
		{[]string{"OPEN"}, "END", false}, {[]string{"OPEN", "START"}, "END", true},
		{[]string{"OPEN"}, "ERROR", true}, {[]string{"OPEN", "ERROR"}, "START", false},
		{[]string{"OPEN", "START", "END"}, "ERROR", false},
	} {
		if got := CanRecord(tc.prior, tc.next); got != tc.ok {
			t.Fatalf("%v -> %s = %v", tc.prior, tc.next, got)
		}
	}
}
func TestEventRejectsUnboundedCodesAndInvalidParents(t *testing.T) {
	good := Event{SessionID: "00000000-0000-4000-8000-000000000002", ContentType: "MOVIE", ContentID: "00000000-0000-4000-8000-000000000003", Kind: "OPEN"}
	if !good.Valid() {
		t.Fatal("valid open rejected")
	}
	for _, edit := range []func(*Event){func(e *Event) { e.ContentType = "EPISODE" }, func(e *Event) { e.Kind = "WATCH" }, func(e *Event) { e.ErrorCode = "https://secret.test/?token=x" }, func(e *Event) { e.Kind = "ERROR" }, func(e *Event) { e.SessionID = "bad" }} {
		event := good
		edit(&event)
		if event.Valid() {
			t.Fatalf("accepted %+v", event)
		}
	}
}

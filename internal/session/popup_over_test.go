package session

import (
	"strings"
	"testing"
)

// TestPopupOverNamesAWindowThatExists refuses a popup over a window the
// session does not have, and records the id of one it does, so the popup keeps
// covering that window after its name or index changes hands.
func TestPopupOverNamesAWindowThatExists(t *testing.T) {
	d, sp := startTestDaemon(t)
	makeSessionWithWindow(t, d, "work")
	attachTUI(t, sp, "work")
	c := dialVerb(t, sp)

	e := errorOf(t, c.call(t, `{"id":1,"verb":"popup","params":{"session":"work","over":"nope","command":["sleep","30"]}}`))
	if msg, _ := e["message"].(string); !strings.Contains(msg, "nope") {
		t.Errorf("the refusal does not name the missing window: %v", e)
	}

	target := d.manager.GetSession("work").GetState().Windows[0].ID
	res := result(t, c.call(t, `{"id":2,"verb":"popup","params":{"session":"work","over":"0","command":["sleep","30"]}}`))
	id, _ := res["window_id"].(string)
	popup, ok := findWindowState(d.manager.GetSession("work").GetState(), id)
	if !ok {
		t.Fatalf("no popup %q in the session", id)
	}
	if popup.PopupOver != target {
		t.Errorf("the popup covers %q, want the window's id %q", popup.PopupOver, target)
	}
}

// TestClientSyncCannotMoveAPopupOver keeps the covered window daemon-owned,
// the way the popup's size is.
func TestClientSyncCannotMoveAPopupOver(t *testing.T) {
	canonical := &SessionState{Windows: []WindowState{{ID: "w1", Popup: true, IsFloating: true, PopupOver: "w2"}, {ID: "w2"}}}
	incoming := &SessionState{Windows: []WindowState{{ID: "w1", Popup: true, PopupOver: "w9"}, {ID: "w2"}}}
	retainDaemonExclusive(incoming, canonical)
	if got := incoming.Windows[0].PopupOver; got != "w2" {
		t.Errorf("a client sync moved the popup over %q, want w2", got)
	}
}

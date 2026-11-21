package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// TestPaneContentShowsTheGuestsPointer: over a pane's content the pointer is
// the shape the program asked for with OSC 22, the border keeps its own
// shapes, and a shape tuios does not know is not passed on to the host.
func TestPaneContentShowsTheGuestsPointer(t *testing.T) {
	w := &terminal.Window{ID: "a", X: 0, Y: 0, Width: 20, Height: 10}
	m := &OS{Windows: []*terminal.Window{w}, FocusedWindow: 0}

	m.UpdatePointerForPosition(5, 5)
	if got := m.CurrentPointer(); got != PointerDefault {
		t.Fatalf("content with no OSC 22: pointer %q, want default", got)
	}

	w.SetGuestPointer([]byte("22;crosshair"))
	m.UpdatePointerForPosition(5, 5)
	if got := m.CurrentPointer(); got != "crosshair" {
		t.Fatalf("content after OSC 22 crosshair: pointer %q", got)
	}
	m.UpdatePointerForPosition(0, 5)
	if got := m.CurrentPointer(); got != PointerEWResize {
		t.Fatalf("the left border took the guest's shape: %q", got)
	}

	w.SetGuestPointer([]byte("22;\x1b]0;evil"))
	m.UpdatePointerForPosition(5, 5)
	if got := m.CurrentPointer(); got != PointerDefault {
		t.Fatalf("an unknown shape reached the host: %q", got)
	}

	w.SetGuestPointer([]byte("22;text"))
	w.Tiled = true
	m.UpdatePointerForPosition(5, 5)
	if got := m.CurrentPointer(); got != "text" {
		t.Fatalf("a borderless pane did not show the guest's shape: %q", got)
	}
}

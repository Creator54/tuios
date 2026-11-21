package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// TestZenSoloHidesTheOnlyPanesFrame: zen_mode = "solo" is "always" until the
// screen holds a single pane, which then loses its frame too. A pane on
// another workspace or minimized does not count as a second one.
func TestZenSoloHidesTheOnlyPanesFrame(t *testing.T) {
	a := &terminal.Window{ID: "a"}
	m := &OS{Windows: []*terminal.Window{a}, FocusedWindow: 0}
	m.Settings.ZenMode = config.ZenModeSolo
	if !m.zenBordersHidden(true) {
		t.Fatal("the only pane on screen kept its frame")
	}

	b := &terminal.Window{ID: "b"}
	m.Windows = append(m.Windows, b)
	if m.zenBordersHidden(true) {
		t.Fatal("the focused pane lost its frame with a second pane on screen")
	}
	if !m.zenBordersHidden(false) {
		t.Fatal("an unfocused pane kept its frame")
	}

	b.PopupOver = "a"
	if !m.zenBordersHidden(true) {
		t.Fatal("a popup over the only pane counted as a second pane on screen")
	}
	b.PopupOver = "gone"
	if m.zenBordersHidden(true) {
		t.Fatal("a popup over no shown pane did not count as a second pane")
	}
	b.PopupOver = ""

	b.Minimized = true
	if !m.zenBordersHidden(true) {
		t.Fatal("a minimized pane counted as a second pane on screen")
	}
	b.Minimized, b.Workspace = false, 1
	if !m.zenBordersHidden(true) {
		t.Fatal("a pane on another workspace counted as a second pane on screen")
	}

	m.Settings.ZenMode = config.ZenModeAlways
	if m.zenBordersHidden(true) {
		t.Fatal("always hid the focused pane's frame")
	}
}

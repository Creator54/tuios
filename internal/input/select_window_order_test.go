package input

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// select_window_N counts tiled panes as they read on the screen, so pane 1 is
// the left one even when the right one was opened first, and a zoomed pane
// keeps the number of the place it left.
func TestSelectWindowCountsTiledPanesByPlace(t *testing.T) {
	o := osWithBindings(t, func(*config.KeybindingsConfig) {})
	o.AutoTiling = true
	right := &terminal.Window{ID: "right", X: 119, Workspace: o.CurrentWorkspace}
	bottomLeft := &terminal.Window{ID: "bottom-left", Y: 35, Workspace: o.CurrentWorkspace}
	left := &terminal.Window{ID: "left", Workspace: o.CurrentWorkspace}
	o.Windows = []*terminal.Window{right, bottomLeft, left}

	for num, want := range []string{"left", "right", "bottom-left"} {
		selectWindowByIndex(num+1, o)
		if got := o.Windows[o.FocusedWindow].ID; got != want {
			t.Errorf("select_window_%d focused %s, want %s", num+1, got, want)
		}
	}

	right.Zoomed, right.X, right.PreZoomX = true, 0, 119
	selectWindowByIndex(1, o)
	if got := o.Windows[o.FocusedWindow].ID; got != "left" {
		t.Errorf("with the right pane zoomed, select_window_1 focused %s, want left", got)
	}
}

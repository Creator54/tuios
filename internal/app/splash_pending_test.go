package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

// TestNoSplashWhileAWindowIsOnItsWay: the splash is for a session that is
// empty, not one whose first or next window the daemon has yet to send.
// Drawing it in that gap is the flash before a new pane appears.
func TestNoSplashWhileAWindowIsOnItsWay(t *testing.T) {
	m := &OS{UserConfig: &config.UserConfig{}}
	m.UserConfig.Startup.OpenDefaultWindow = true
	if !m.windowOnItsWay() {
		t.Fatal("before startup, the configured default window did not count as on its way")
	}
	m.startupApplied = true
	if m.windowOnItsWay() {
		t.Fatal("an empty session after startup counted a window on its way")
	}
	m.defaultWindowPending = true
	if !m.windowOnItsWay() {
		t.Fatal("the pending default window was not on its way")
	}
	m.defaultWindowPending, m.daemonWindowIntent = false, true
	if !m.windowOnItsWay() {
		t.Fatal("a window asked of the daemon was not on its way")
	}
}

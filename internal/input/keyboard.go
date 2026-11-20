package input

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Gaurav-Gosain/tuios/internal/app"
)

func selectWindowByIndex(num int, o *app.OS) {
	panes := o.NumberedPanes()
	if num < 1 || num > len(panes) {
		return
	}
	o.FocusWindow(o.WindowIndex(panes[num-1]))
}

func handleLeftKey(msg tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
	if o.ShowHelp && !o.HelpSearchMode {
		o.HelpStepCategory(-1)
		return o, nil
	}
	return o, nil
}

func handleRightKey(msg tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
	if o.ShowHelp && !o.HelpSearchMode {
		o.HelpStepCategory(1)
		return o, nil
	}
	return o, nil
}

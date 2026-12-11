package main

import (
	"fmt"

	"github.com/egoist/mygo"
)

// trayMenu builds the notification-area menu from the current state.
func (a *uiApp) trayMenu(states []AppState) *mygo.Menu {
	running := 0
	for _, st := range states {
		if st.Status == StatusRunning {
			running++
		}
	}

	items := []*mygo.MenuItem{
		{
			Label: a.T("打开 RunDeck"),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.showWindow() },
		},
		mygo.Separator(),
		{
			Label:    a.T("全部启动"),
			Disabled: running == len(states) && len(states) > 0,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.mgr.StartAll()
			},
		},
		{
			Label:    a.T("全部停止"),
			Disabled: running == 0,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.mgr.StopAll()
			},
		},
	}

	if len(states) > 0 {
		items = append(items, mygo.Separator())
	}
	for _, st := range states {
		st := st
		label := a.T("启动 · ") + st.Config.Name
		if st.Status.Busy() {
			label = a.T("停止 · ") + st.Config.Name
		}
		badge := a.statusLabel(st.Status)
		if st.PID > 0 {
			badge = fmt.Sprintf("PID %d", st.PID)
		}
		items = append(items, &mygo.MenuItem{
			Label: label,
			Badge: badge,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if st.Status.Busy() {
					a.mgr.Stop(st.Config.ID)
				} else {
					a.mgr.Start(st.Config.ID)
				}
			},
		})
	}

	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{
			Label: a.T("退出 RunDeck"),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.quit() },
		},
	)
	return mygo.NewMenu(items)
}

func (a *uiApp) showWindow() {
	if a.win == nil {
		return
	}
	if a.win.IsMinimized() {
		a.win.Restore()
	}
	a.win.Show()
	a.win.Focus()
}

func (a *uiApp) quit() {
	a.quitting = true
	mygo.App.Quit()
}

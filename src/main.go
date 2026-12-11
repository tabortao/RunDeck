// RunDeck is a tray-resident launcher for web apps on Windows: it starts
// them without a console window, keeps their whole process tree, follows
// their output, and brings them back when they crash.
//
// It is built with Go and MyGo's native user interface: no webview, no
// frontend build, one executable. Build it with build.ps1, which also
// stamps the exe icon and makes the installer.
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const version = "1.0.0"

// githubURL is the project page shown in the About dialog.
const githubURL = "https://github.com/tabortao/RunDeck"

var theApp *uiApp

// openAtLogin and setOpenAtLogin go through MyGo's platform layer, which
// needs the running app; tests and early calls fall back to the saved value.
func openAtLogin(known bool) bool {
	if !mygo.App.IsReady() {
		return known
	}
	return mygo.App.OpenAtLogin()
}

func setOpenAtLogin(on bool) error {
	if !mygo.App.IsReady() {
		return nil
	}
	return mygo.App.SetOpenAtLogin(on)
}

func main() {
	mygo.App.SetName("RunDeck")
	mygo.App.SetVersion(version)

	// One RunDeck per user: a second launch brings the window back instead.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	store, err := newStore()
	if err != nil {
		log.Fatal("RunDeck: ", err)
	}
	mgr := newManager(store)

	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		if theApp != nil {
			theApp.showWindow()
		}
	})

	mygo.App.WhenReady(func() {
		a := newUI(mgr)
		theApp = a

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:    "RunDeck",
			Width:    1180,
			Height:   820,
			MinWidth: 920, MinHeight: 600,
			Hidden:  mygo.App.WasOpenedAtLogin(),
			Content: ui.View(a.view),
			// The view draws the title bar and its buttons; the window keeps
			// its shadow, rounded corners and resizing edges.
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			BackgroundColor:   "light-dark(#f2f2f5, #17171b)",
		})
		a.win = win
		_ = win.SetIcon(appIconPNG(64))

		a.maximized.Set(win.IsMaximized())
		win.OnMaximize(func() { a.maximized.Set(true) })
		win.OnUnmaximize(func() { a.maximized.Set(false) })
		win.OnRestore(func() { a.maximized.Set(false) })

		win.OnClose(func(e *mygo.CloseEvent) {
			if a.quitting || !mgr.Settings().CloseToTray {
				return
			}
			e.PreventDefault()
			win.Hide()
		})
		win.OnShow(func() {
			// Logs stop following while the window is hidden.
			if a.c != nil {
				a.syncLogs(a.selected.Peek())
			}
		})

		tray, err := mygo.NewTray(mygo.TrayOptions{
			ID:             "rundeck",
			Icon:           trayIconPNG(32),
			IconIsTemplate: true,
			ToolTip:        a.T("RunDeck · Web 应用启动管理器"),
		})
		if err != nil {
			log.Println("RunDeck: 托盘图标创建失败：", err)
		} else {
			a.tray = tray
			// A left click on the icon brings the window back; the menu opens
			// on a right click.
			tray.OnClick(a.showWindow)
			states, running := mgr.Snapshot()
			tray.SetMenu(a.trayMenu(states))
			tray.SetToolTip(a.Tf("RunDeck · 运行中 %d/%d", running, len(states)))
		}

		if mgr.Settings().StartAutoApps {
			go mgr.StartAuto()
		}
	})

	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if theApp != nil {
			theApp.quitting = true
			theApp.saveLayout()
		}
		mgr.Shutdown()
	})

	if err := mygo.App.Run(); err != nil {
		fmt.Println("RunDeck:", err)
	}
}

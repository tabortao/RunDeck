//go:build windows

package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestRenderSnapshots writes the window to PNG without a screen, so the
// light and dark looks can be checked in a test run:
//
//	$env:RUNDECK_SNAP="D:\tmp\snap"; go test -run TestRenderSnapshots
func TestRenderSnapshots(t *testing.T) {
	dir := os.Getenv("RUNDECK_SNAP")
	if dir == "" {
		t.Skip("set RUNDECK_SNAP to a folder to write snapshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	variants := []struct {
		name string
		mode string
		lang Lang
	}{
		{"light", appearanceLight, LangZh},
		{"dark", appearanceDark, LangZh},
		{"en", appearanceLight, LangEn},
	}
	for _, v := range variants {
		mode := v.mode
		t.Setenv("RUNDECK_HOME", t.TempDir())
		store, err := newStore()
		if err != nil {
			t.Fatal(err)
		}
		mgr := newManager(store)
		t.Cleanup(mgr.Shutdown)

		_ = mgr.Add(AppConfig{Name: "GreenDesk 绿建工作台", Exe: os.Args[0], Args: "-m backend.app.cli serve",
			Dir: `D:\Code\Python\GreenDesk`, URL: "http://127.0.0.1:8000", AutoStart: true,
			Policy: RestartOnFailure, RestartDelaySec: 3, MaxRestarts: 5})
		_ = mgr.Add(AppConfig{Name: "领亚 OCR 服务", Exe: os.Args[0], URL: "http://127.0.0.1:8099",
			Policy: RestartOnFailure, RestartDelaySec: 2, MaxRestarts: 3})
		_ = mgr.Add(AppConfig{Name: "静态站点", Exe: os.Args[0], Policy: RestartNever})
		_ = mgr.Add(AppConfig{Name: "批处理示例", Exe: os.Args[0], Policy: RestartNever})

		_ = mgr.ApplySettings(Settings{Appearance: mode, Language: string(v.lang), LogLines: 2000,
			CloseToTray: true, StartAutoApps: true, SplitPercent: 58})

		// The log panel follows the manager's buffer, as in the app.
		first := mgr.appList()[0].ID
		mgr.mu.Lock()
		if inst := mgr.insts[first]; inst != nil {
			for _, line := range sampleLog {
				inst.logs.WriteLine(strings.ReplaceAll(line, "23:24:", ""))
			}
		}
		mgr.mu.Unlock()

		a := newUI(mgr)
		states, running := mgr.Snapshot()
		a.apply(states, running, mgr.Version())
		// Pretend two apps run, so the table shows the live columns.
		if rows := a.apps.Peek(); len(rows) >= 2 {
			rows[0].status.Set(StatusRunning)
			rows[0].pid.Set(41220)
			rows[0].started.Set(time.Now().Add(-93 * time.Minute))
			rows[1].status.Set(StatusRunning)
			rows[1].pid.Set(23884)
			rows[1].started.Set(time.Now().Add(-12 * time.Minute))
			a.running.Set(2)
			a.selected.Set(rows[0].id)
			a.syncLogs(rows[0].id)
		}

		if v.name == "en" {
			a.settings.Set(true)
			writePNG(t, filepath.Join(dir, "settings-en.png"), ui.Render(a.view, 1180, 780, 1))
			a.settings.Set(false)
			a.about.Set(true)
			writePNG(t, filepath.Join(dir, "about-en.png"), ui.Render(a.view, 1180, 780, 1))
			a.about.Set(false)

			a.editing.Set(&appDraft{cfg: AppConfig{
				Name: "GreenDesk", Exe: `D:\Code\Python\GreenDesk\.venv\Scripts\python.exe`,
				Args: "-m backend.app.cli serve", Dir: `D:\Code\Python\GreenDesk`,
				URL: "http://127.0.0.1:8000", Policy: RestartOnFailure,
				RestartDelaySec: 3, MaxRestarts: 5, AutoStart: true,
			}})
			writePNG(t, filepath.Join(dir, "form-en.png"), ui.Render(a.view, 1180, 780, 1))
			a.editing.Set(nil)
		}

		if v.name == "light" {
			a.settings.Set(true)
			writePNG(t, filepath.Join(dir, "settings.png"), ui.Render(a.view, 1180, 780, 1))
			a.settings.Set(false)

			a.editing.Set(&appDraft{cfg: AppConfig{
				ID: "greendesk", Name: "GreenDesk 绿建工作台",
				Exe:  `D:\Code\Python\GreenDesk\.venv\Scripts\python.exe`,
				Args: "-m backend.app.cli serve", Dir: `D:\Code\Python\GreenDesk`,
				URL: "http://127.0.0.1:8000", Policy: RestartOnFailure,
				RestartDelaySec: 3, MaxRestarts: 5, AutoStart: true,
			}})
			writePNG(t, filepath.Join(dir, "form.png"), ui.Render(a.view, 1180, 780, 1))
			a.editing.Set(nil)

			a.about.Set(true)
			writePNG(t, filepath.Join(dir, "about.png"), ui.Render(a.view, 1180, 780, 1))
			a.about.Set(false)
		}

		img := ui.Render(a.view, 1180, 780, 1)
		writePNG(t, filepath.Join(dir, v.name+".png"), img)
	}
}

var sampleLog = []string{
	"23:24:01  INFO:     Started server process [44944]",
	"23:24:01  INFO:     Waiting for application startup.",
	"23:24:02  INFO:     Application startup complete.",
	"23:24:02  INFO:     Uvicorn running on http://0.0.0.0:8000",
	"23:24:05  INFO:     127.0.0.1:10006 - \"GET /api/projects?status=active HTTP/1.1\" 200 OK",
	"23:24:05  INFO:     127.0.0.1:10007 - \"GET /api/knowledge/articles?page=1 HTTP/1.1\" 200 OK",
	"23:24:09  WARNING:  slow response 812ms on /api/reports",
	"23:24:12  INFO:     已同步 34 个报告类型配置",
	"23:24:15  INFO:     用户 admin 登录成功，加载 128 份报告模板",
	"23:24:12  INFO:     127.0.0.1:10018 - \"GET /api/todos/summary HTTP/1.1\" 200 OK",
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
	t.Log("wrote", path)
}

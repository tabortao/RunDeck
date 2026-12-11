//go:build windows

package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func testUI(t *testing.T) (*uiApp, *Manager) {
	t.Helper()
	t.Setenv("RUNDECK_HOME", t.TempDir())
	store, err := newStore()
	if err != nil {
		t.Fatal(err)
	}
	mgr := newManager(store)
	t.Cleanup(mgr.Shutdown)
	if err := mgr.Add(AppConfig{
		Name: "领亚 OCR", Exe: os.Args[0], Args: "--port 8080",
		AutoStart: true, Policy: RestartOnFailure, RestartDelaySec: 3, MaxRestarts: 5,
	}); err != nil {
		t.Fatal(err)
	}
	if err := mgr.Add(AppConfig{Name: "静态站点", Exe: os.Args[0], Policy: RestartNever}); err != nil {
		t.Fatal(err)
	}
	a := newUI(mgr)
	states, running := mgr.Snapshot()
	a.apply(states, running, mgr.Version())
	return a, mgr
}

func TestViewBuildsWithoutUntrackedReads(t *testing.T) {
	a, _ := testUI(t)
	tr := ui.NewTester(a.view, 1180, 820)
	defer tr.Close()

	text := strings.Join(tr.Texts(), "\n")
	for _, want := range []string{"RunDeck", "领亚 OCR", "静态站点", "全部启动", "全部停止",
		"新建应用", "日志", "已停止", "运行中 0 / 2", "崩溃重启"} {
		if !strings.Contains(text, want) {
			t.Fatalf("window text is missing %q:\n%s", want, text)
		}
	}
	if untracked := tr.Untracked(); len(untracked) > 0 {
		t.Fatalf("signals read outside a binding: %v", untracked)
	}
	if stats := tr.Stats(); stats.Frames == 0 {
		t.Fatal("no frame was built")
	}
}

func TestEmptyStateAndFormDialog(t *testing.T) {
	t.Setenv("RUNDECK_HOME", t.TempDir())
	store, err := newStore()
	if err != nil {
		t.Fatal(err)
	}
	mgr := newManager(store)
	t.Cleanup(mgr.Shutdown)

	a := newUI(mgr)
	tr := ui.NewTester(a.view, 1180, 820)
	defer tr.Close()

	if text := strings.Join(tr.Texts(), "\n"); !strings.Contains(text, "还没有应用") {
		t.Fatalf("empty state missing:\n%s", text)
	}
	if err := tr.Click("新建第一个应用"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Advance(0)
	text := strings.Join(tr.Texts(), "\n")
	for _, want := range []string{"新建应用", "应用名称", "可执行文件", "启动参数", "工作目录", "环境变量", "保存"} {
		if !strings.Contains(text, want) {
			t.Fatalf("form is missing %q:\n%s", want, text)
		}
	}
	if err := tr.Click("取消"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	tr.Advance(0)
	if text := strings.Join(tr.Texts(), "\n"); strings.Contains(text, "应用名称") {
		t.Fatal("form stayed open after Cancel")
	}
}

func TestSettingsDialogOpens(t *testing.T) {
	a, _ := testUI(t)
	tr := ui.NewTester(a.view, 1180, 820)
	defer tr.Close()
	tr.Advance(300 * time.Millisecond)

	if err := tr.Click("设置"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Advance(0)
	text := strings.Join(tr.Texts(), "\n")
	for _, want := range []string{"开机自启", "关闭窗口时最小化到托盘", "日志保留行数", "打开配置目录", "备份配置", "还原配置", "语言"} {
		if !strings.Contains(text, want) {
			t.Fatalf("settings is missing %q:\n%s", want, text)
		}
	}
	if err := tr.Click("保存"); err != nil {
		t.Fatalf("save: %v", err)
	}
	tr.Advance(0)
	if text := strings.Join(tr.Texts(), "\n"); strings.Contains(text, "日志保留行数") {
		t.Fatal("settings stayed open after Save")
	}
}

func TestAboutDialogOpens(t *testing.T) {
	a, _ := testUI(t)
	tr := ui.NewTester(a.view, 1180, 820)
	defer tr.Close()
	tr.Advance(300 * time.Millisecond)

	if err := tr.Click("关于"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Advance(0)
	text := strings.Join(tr.Texts(), "\n")
	for _, want := range []string{"RunDeck", "纯 Go + MyGo", "github.com/tabortao/RunDeck"} {
		if !strings.Contains(text, want) {
			t.Fatalf("about is missing %q:\n%s", want, text)
		}
	}
}

func TestLanguageToggle(t *testing.T) {
	a, mgr := testUI(t)
	tr := ui.NewTester(a.view, 1180, 820)
	defer tr.Close()
	tr.Advance(300 * time.Millisecond)

	if text := strings.Join(tr.Texts(), "\n"); !strings.Contains(text, "全部启动") {
		t.Fatalf("Chinese interface missing:\n%s", text)
	}
	if err := tr.Click("切换语言"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Advance(300 * time.Millisecond)

	text := strings.Join(tr.Texts(), "\n")
	for _, want := range []string{"Start all", "Stop all", "Settings", "About",
		"Uptime", "Autostart", "Restart", "Actions", "Logs", "Follow"} {
		if !strings.Contains(text, want) {
			t.Fatalf("English interface is missing %q:\n%s", want, text)
		}
	}
	if got := mgr.Settings().Language; got != string(LangEn) {
		t.Fatalf("saved language = %q, want en", got)
	}

	if err := tr.Click("Switch language"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Advance(300 * time.Millisecond)
	if text := strings.Join(tr.Texts(), "\n"); !strings.Contains(text, "全部启动") {
		t.Fatalf("did not switch back to Chinese:\n%s", text)
	}
}

//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testManager(t *testing.T) (*Manager, *Store) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("RUNDECK_HOME", home)
	store, err := newStore()
	if err != nil {
		t.Fatal(err)
	}
	mgr := newManager(store)
	t.Cleanup(mgr.Shutdown)
	return mgr, store
}

func waitFor(t *testing.T, what string, timeout time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func stateOf(mgr *Manager, id string) AppState {
	states, _ := mgr.Snapshot()
	for _, st := range states {
		if st.Config.ID == id {
			return st
		}
	}
	return AppState{}
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := openProcess(pid)
	if err != nil {
		return false
	}
	defer closeHandle(h)
	code, err := exitCodeOf(h)
	return err == nil && code == stillActive
}

// TestStartAndStopBatchApp checks that a .bat file runs without a console
// window and is cleaned up with its children.
func TestStartAndStopBatchApp(t *testing.T) {
	mgr, _ := testManager(t)

	dir := t.TempDir()
	bat := filepath.Join(dir, "loop.bat")
	body := "@echo off\r\necho hello from batch\r\nping -n 120 127.0.0.1 >nul\r\n"
	if err := os.WriteFile(bat, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := AppConfig{Name: "批处理", Exe: bat, Policy: RestartNever, RestartDelaySec: 1}
	if err := mgr.Add(cfg); err != nil {
		t.Fatal(err)
	}
	id := mgr.appList()[0].ID

	mgr.Start(id)
	waitFor(t, "running", 8*time.Second, func() bool { return stateOf(mgr, id).Status == StatusRunning })

	st := stateOf(mgr, id)
	if st.PID <= 0 {
		t.Fatalf("pid = %d", st.PID)
	}

	waitFor(t, "log output", 5*time.Second, func() bool {
		_, entries := mgr.LogSnapshot(id)
		for _, e := range entries {
			if strings.Contains(e.Text, "hello from batch") {
				return true
			}
		}
		return false
	})

	mgr.Stop(id)
	waitFor(t, "stopped", 8*time.Second, func() bool {
		st := stateOf(mgr, id)
		return st.Status == StatusStopped && st.PID == 0
	})
	waitFor(t, "process gone", 5*time.Second, func() bool { return !processAlive(st.PID) })
}

// TestRestartOnCrash checks the restart policy and its cap.
func TestRestartOnCrash(t *testing.T) {
	mgr, _ := testManager(t)

	comspec := os.Getenv("ComSpec")
	if comspec == "" {
		t.Skip("no ComSpec")
	}
	cfg := AppConfig{
		Name: "崩溃", Exe: comspec, Args: "/c exit 1",
		Policy: RestartOnFailure, RestartDelaySec: 1, MaxRestarts: 2,
	}
	if err := mgr.Add(cfg); err != nil {
		t.Fatal(err)
	}
	id := mgr.appList()[0].ID
	mgr.Start(id)

	waitFor(t, "crash after restarts", 20*time.Second, func() bool {
		st := stateOf(mgr, id)
		return st.Status == StatusCrashed && st.Restarts >= 2
	})
	st := stateOf(mgr, id)
	if st.Restarts != 2 {
		t.Fatalf("restarts = %d, want 2", st.Restarts)
	}
	if !strings.Contains(st.LastErr, "重启") {
		t.Fatalf("last error = %q", st.LastErr)
	}
}

// TestNeverRestart keeps a crashing app down.
func TestNeverRestart(t *testing.T) {
	mgr, _ := testManager(t)
	comspec := os.Getenv("ComSpec")
	if comspec == "" {
		t.Skip("no ComSpec")
	}
	if err := mgr.Add(AppConfig{Name: "退出", Exe: comspec, Args: "/c exit 3", Policy: RestartNever}); err != nil {
		t.Fatal(err)
	}
	id := mgr.appList()[0].ID
	mgr.Start(id)
	waitFor(t, "exit", 10*time.Second, func() bool {
		st := stateOf(mgr, id)
		return st.Status == StatusCrashed && st.PID == 0
	})
	if st := stateOf(mgr, id); st.ExitCode != 3 {
		t.Fatalf("exit code = %d, want 3", st.ExitCode)
	}
	if st := stateOf(mgr, id); st.Restarts != 0 {
		t.Fatalf("restarts = %d, want 0", st.Restarts)
	}
}

func TestAddUpdateDeletePersist(t *testing.T) {
	mgr, store := testManager(t)

	if err := mgr.Add(AppConfig{Name: "  ", Exe: ""}); err == nil {
		t.Fatal("an app without an executable was added")
	}
	if err := mgr.Add(AppConfig{Name: "服务一", Exe: os.Args[0], Policy: RestartOnFailure, MaxRestarts: 4}); err != nil {
		t.Fatal(err)
	}
	apps := mgr.appList()
	if len(apps) != 1 || apps[0].Name != "服务一" {
		t.Fatalf("apps = %+v", apps)
	}
	cfg := apps[0]
	cfg.Name = "服务一（改名）"
	cfg.Policy = RestartAlways
	if err := mgr.Update(cfg); err != nil {
		t.Fatal(err)
	}
	if got := mgr.appList()[0]; got.Name != "服务一（改名）" || got.Policy != RestartAlways {
		t.Fatalf("after update: %+v", got)
	}

	// A fresh manager reads the same file back.
	again := newManager(store)
	if got := again.appList(); len(got) != 1 || got[0].Name != "服务一（改名）" {
		t.Fatalf("persisted = %+v", got)
	}

	mgr.Delete(cfg.ID)
	if len(mgr.appList()) != 0 {
		t.Fatal("app was not deleted")
	}
	if len(newManager(store).appList()) != 0 {
		t.Fatal("deletion was not persisted")
	}
}

func TestReorderApps(t *testing.T) {
	mgr, _ := testManager(t)
	for _, name := range []string{"A", "B", "C"} {
		if err := mgr.Add(AppConfig{Name: name, Exe: os.Args[0]}); err != nil {
			t.Fatal(err)
		}
	}
	mgr.Reorder([]int{2}, 0) // C to the front
	names := mgr.sortedNames()
	if strings.Join(names, "") != "ABC" {
		t.Fatalf("sorted = %v", names)
	}
	ordered := []string{}
	for _, a := range mgr.appList() {
		ordered = append(ordered, a.Name)
	}
	if strings.Join(ordered, "") != "CAB" {
		t.Fatalf("order = %v", ordered)
	}
}

func TestApplySettingsAndLogCap(t *testing.T) {
	mgr, store := testManager(t)
	if err := mgr.ApplySettings(Settings{LogLines: 300, CloseToTray: true, SplitPercent: 55}); err != nil {
		t.Fatal(err)
	}
	if got := mgr.Settings(); got.LogLines != 300 || got.SplitPercent != 55 {
		t.Fatalf("settings = %+v", got)
	}
	if got := newManager(store).Settings(); got.LogLines != 300 {
		t.Fatalf("persisted settings = %+v", got)
	}
}

func TestClearLog(t *testing.T) {
	mgr, _ := testManager(t)
	if err := mgr.Add(AppConfig{Name: "清空", Exe: os.Args[0]}); err != nil {
		t.Fatal(err)
	}
	id := mgr.appList()[0].ID
	mgr.ClearLog(id)
	_, entries := mgr.LogSnapshot(id)
	if len(entries) != 1 || !strings.Contains(entries[0].Text, "log cleared") {
		t.Fatalf("entries = %+v", entries)
	}
}

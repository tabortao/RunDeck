//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigBackupRoundTrip(t *testing.T) {
	mgr, store := testManager(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(mgr.Add(AppConfig{Name: "A", Exe: os.Args[0]}))
	must(mgr.Add(AppConfig{Name: "B", Exe: os.Args[0], AutoStart: true}))
	must(mgr.ApplySettings(Settings{Language: string(LangEn), LogLines: 400,
		CloseToTray: false, StartAutoApps: true, SplitPercent: 40}))

	backup := filepath.Join(t.TempDir(), "backup.json")
	must(store.Export(backup))

	// Change everything, then restore the file.
	must(mgr.Add(AppConfig{Name: "C", Exe: os.Args[0]}))
	must(mgr.ApplySettings(Settings{Language: string(LangZh), LogLines: 900,
		CloseToTray: true, StartAutoApps: true, SplitPercent: 70}))

	data, err := os.ReadFile(backup)
	must(err)
	cfg, err := DecodeConfig(data)
	must(err)
	must(mgr.Import(cfg))

	apps := mgr.appList()
	if len(apps) != 2 || apps[0].Name != "A" || apps[1].Name != "B" {
		t.Fatalf("apps after restore = %+v", apps)
	}
	if !apps[1].AutoStart {
		t.Fatal("autostart flag was lost")
	}
	st := mgr.Settings()
	if st.Language != string(LangEn) || st.LogLines != 400 || st.CloseToTray || st.SplitPercent != 40 {
		t.Fatalf("settings after restore = %+v", st)
	}

	// And it is on disk, so the next launch sees it too.
	again := newManager(store)
	if got := again.appList(); len(got) != 2 || got[1].Name != "B" {
		t.Fatalf("persisted after restore = %+v", got)
	}
	if got := again.Settings(); got.LogLines != 400 {
		t.Fatalf("persisted settings = %+v", got)
	}
}

func TestDecodeConfigRepairs(t *testing.T) {
	data := []byte(`{
		"apps": [
			{"id": "", "name": "", "exe": "a.exe"},
			{"id": "", "name": "dup", "exe": "b.exe"},
			null
		],
		"settings": {"logLines": 1, "language": "fr", "splitPercent": 999}
	}`)
	cfg, err := DecodeConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Apps) != 2 {
		t.Fatalf("apps = %d, want 2 (null dropped)", len(cfg.Apps))
	}
	if cfg.Apps[0].ID == "" || cfg.Apps[0].ID == cfg.Apps[1].ID {
		t.Fatalf("ids = %q, %q", cfg.Apps[0].ID, cfg.Apps[1].ID)
	}
	if cfg.Apps[0].Name != "a.exe" {
		t.Fatalf("name = %q, want a.exe", cfg.Apps[0].Name)
	}
	if cfg.Settings.Language != string(LangZh) || cfg.Settings.LogLines != 100 || cfg.Settings.SplitPercent == 999 {
		t.Fatalf("settings = %+v", cfg.Settings)
	}

	if _, err := DecodeConfig([]byte("{not json")); err == nil {
		t.Fatal("broken JSON was accepted")
	}
}

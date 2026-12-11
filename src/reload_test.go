//go:build windows

package main

import (
	"os"
	"testing"
)

func TestRefreshFromDiskAddsAndRemoves(t *testing.T) {
	mgr, store := testManager(t)
	if err := mgr.Add(AppConfig{Name: "A", Exe: os.Args[0]}); err != nil {
		t.Fatal(err)
	}

	// Another program appends an app to config.json.
	cfg := store.Load()
	cfg.Apps = append(cfg.Apps, &AppConfig{Name: "B", Exe: os.Args[0], URL: "127.0.0.1:9000"})
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if !mgr.RefreshFromDisk() {
		t.Fatal("the new app was not picked up")
	}
	apps := mgr.appList()
	if len(apps) != 2 || apps[1].Name != "B" {
		t.Fatalf("apps = %+v", apps)
	}
	if apps[1].URL != "http://127.0.0.1:9000" {
		t.Fatalf("url = %q, want it normalized", apps[1].URL)
	}

	// And removes one.
	cfg = store.Load()
	cfg.Apps = cfg.Apps[:1]
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if !mgr.RefreshFromDisk() {
		t.Fatal("the removed app was not dropped")
	}
	if apps := mgr.appList(); len(apps) != 1 {
		t.Fatalf("apps = %+v", apps)
	}
}

func TestRefreshFromDiskIgnoresBrokenFile(t *testing.T) {
	mgr, store := testManager(t)
	if err := mgr.Add(AppConfig{Name: "A", Exe: os.Args[0]}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.Path(), []byte("{ not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if mgr.RefreshFromDisk() {
		t.Fatal("a broken file was adopted")
	}
	if apps := mgr.appList(); len(apps) != 1 || apps[0].Name != "A" {
		t.Fatalf("apps = %+v", apps)
	}
	// The broken revision is remembered, so it is not re-read every poll.
	if mgr.RefreshFromDisk() {
		t.Fatal("the same broken file was read again")
	}
}

func TestRefreshFromDiskKeepsRunningApp(t *testing.T) {
	mgr, store := testManager(t)
	if err := mgr.Add(AppConfig{Name: "A", Exe: os.Args[0]}); err != nil {
		t.Fatal(err)
	}
	id := mgr.appList()[0].ID
	cfg := store.Load()
	cfg.Apps[0].Name = "A renamed"
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	mgr.RefreshFromDisk()
	if got := mgr.appList()[0]; got.Name != "A renamed" || got.ID != id {
		t.Fatalf("app = %+v", got)
	}
}

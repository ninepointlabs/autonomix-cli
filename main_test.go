package main

import (
	"testing"

	"github.com/ninepointlabs/autonomix-cli/config"
	"github.com/ninepointlabs/autonomix-cli/pkg/manager"
)

func TestLoadConfigDisableSelfTrack(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)

	prev := disableSelfTrack
	prevMgr := manager.DisableSelfTrack
	disableSelfTrack = "true"
	manager.DisableSelfTrack = true
	t.Cleanup(func() {
		disableSelfTrack = prev
		manager.DisableSelfTrack = prevMgr
	})

	// Empty config should not auto-add autonomix-cli.
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	if len(cfg.Apps) != 0 {
		t.Fatalf("expected 0 apps when self-tracking is disabled, got %d", len(cfg.Apps))
	}

	// Pre-existing self entry should be removed while keeping other apps.
	seed := &config.Config{
		Apps: []config.App{
			{Name: "Autonomix CLI", RepoURL: SelfRepoURL, Version: "0.4.4"},
			{Name: "Repokase", RepoURL: "https://github.com/ninepointlabs/repokase", Version: "0.3.0"},
		},
	}
	if err := config.Save(seed); err != nil {
		t.Fatalf("config.Save() error: %v", err)
	}

	cfg, err = loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() after seed error: %v", err)
	}
	if len(cfg.Apps) != 1 || cfg.Apps[0].Name != "Repokase" {
		t.Fatalf("expected only Repokase to remain, got %+v", cfg.Apps)
	}

	// manager.AddApp should refuse re-adding autonomix-cli when disabled.
	if _, err := manager.AddApp(cfg, "ninepointlabs/autonomix-cli"); err == nil {
		t.Fatal("expected manager.AddApp to reject self-tracking when disabled")
	}
}

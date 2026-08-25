package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load("../../config/config.yaml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != 3250 || cfg.Game.BaseScore != 10 {
		t.Fatalf("unexpected defaults: %#v", cfg)
	}
}

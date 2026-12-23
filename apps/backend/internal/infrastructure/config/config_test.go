package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(nil, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != DefaultPort || cfg.DatabasePath != DefaultDatabasePath {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadUsesEnvironmentAndFlags(t *testing.T) {
	env := func(key string) string {
		switch key {
		case "PORT":
			return "5000"
		case "DATABASE_PATH":
			return "/tmp/app.db"
		default:
			return ""
		}
	}
	cfg, err := Load(nil, env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 5000 || cfg.DatabasePath != "/tmp/app.db" {
		t.Fatalf("unexpected env config: %+v", cfg)
	}
	cfg, err = Load([]string{"-port", "6000"}, env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 6000 {
		t.Fatalf("expected flag to override env, got %d", cfg.Port)
	}
}

func TestLoadRejectsInvalidPorts(t *testing.T) {
	if _, err := Load(nil, func(string) string { return "not-a-port" }); err == nil {
		t.Fatal("expected invalid environment port error")
	}
	if _, err := Load(nil, func(string) string { return "70000" }); err == nil {
		t.Fatal("expected out-of-range environment port error")
	}
	if _, err := Load([]string{"-port", "0"}, nil); err == nil {
		t.Fatal("expected out-of-range flag port error")
	}
	if _, err := Load([]string{"-unknown"}, nil); err == nil {
		t.Fatal("expected unknown flag error")
	}
}

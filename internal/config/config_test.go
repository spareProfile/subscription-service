package config

import "testing"

func TestLoadHttpConfig(t *testing.T) {
	t.Setenv("HTTP_PORT", "8090")
	cfg, err := loadHTTPConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8090 {
		t.Errorf("expected port 8090, got %d", cfg.Port)
	}
}

func TestDefaultHttpConfig(t *testing.T) {
	cfg, err := loadHTTPConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Port)
	}
}

func TestDSN(t *testing.T) {
	dbCfg := DBConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "testuser",
		Password: "testpass",
		DBName:   "testdb",
		SSLMode:  "disable",
	}
	expectedDSN := "postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable"
	cfgDSN := dbCfg.DSN()
	if cfgDSN != expectedDSN {
		t.Errorf("expected DSN %s, got %s", expectedDSN, cfgDSN)
	}
}

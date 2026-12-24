package tests

import (
	"os"
	"testing"

	"blog-rest-api/internal/model"
)

func TestLoad(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"SERVER_HOST", "SERVER_PORT", "DATA_DIR", "LOGS_FILE"} {
		t.Setenv(name, "")
	}
	t.Setenv("JWT_SECRET", "from-environment")
	if _, err := model.LoadConfig(); err == nil {
		t.Fatal("accepted missing .env")
	}
	if err := os.WriteFile(".env", []byte("JWT_SECRET=\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := model.LoadConfig(); err == nil {
		t.Fatal("accepted empty JWT_SECRET in .env")
	}
	if err := os.WriteFile(".env", []byte("JWT_SECRET=test-key\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := model.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address != "0.0.0.0:8080" || cfg.DataDir != "./data" || cfg.LogFile != "./logs.txt" || cfg.JWTSecret != "test-key" {
		t.Fatal("unexpected defaults")
	}

	if err := os.WriteFile(".env", []byte("JWT_SECRET=test-key\nSERVER_PORT=9090\nDATA_DIR=./custom\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SERVER_PORT", "8000")
	cfg, err = model.LoadConfig()
	if err != nil || cfg.Address != "0.0.0.0:8000" || cfg.DataDir != "./custom" {
		t.Fatalf("expected environment to override .env, error %v", err)
	}

	t.Setenv("SERVER_PORT", "65536")
	if _, err := model.LoadConfig(); err == nil {
		t.Fatal("accepted invalid port")
	}
}

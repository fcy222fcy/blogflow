package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"blogflow/pkg/config"
)

func TestLoadOverridesMySQLPasswordFromEnvironment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte(`
server:
  host: "127.0.0.1"
  port: 8080
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "from-file"
  database: "blog"
log:
  level: "info"
`)
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	t.Setenv("MYSQL_PASSWORD", "from-env")

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.MySQL.Password != "from-env" {
		t.Fatalf("expected MYSQL_PASSWORD to override file value, got %q", cfg.MySQL.Password)
	}
}

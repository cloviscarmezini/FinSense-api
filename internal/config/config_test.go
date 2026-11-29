package config

import "testing"

func TestLoadDefaultsLocalAndProduction(t *testing.T) {
	t.Setenv("ENVIRONMENT", "local")
	t.Setenv("PORT", "")
	cfg := Load()
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.S3AccessKey != "minioadmin" {
		t.Fatalf("expected local S3AccessKey default, got %q", cfg.S3AccessKey)
	}

	t.Setenv("ENVIRONMENT", "production")
	t.Setenv("PORT", "9090")
	t.Setenv("S3_ENDPOINT", "")
	t.Setenv("S3_ACCESS_KEY", "")
	t.Setenv("S3_SECRET_KEY", "")
	t.Setenv("S3_BUCKET", "")
	prodCfg := Load()
	if prodCfg.Port != "9090" {
		t.Fatalf("expected port 9090, got %s", prodCfg.Port)
	}
	if prodCfg.S3Endpoint != "" || prodCfg.S3AccessKey != "" || prodCfg.S3SecretKey != "" || prodCfg.S3Bucket != "" {
		t.Fatalf("expected empty S3 defaults in production when unset")
	}
}

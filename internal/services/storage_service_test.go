package services

import (
	"context"
	"testing"

	"finsense-api/internal/config"
)

func TestNewStorageServiceEmptyVarsDoesNotCrash(t *testing.T) {
	cfg := &config.Config{
		S3Endpoint:  "",
		S3Bucket:    "",
		S3AccessKey: "",
		S3SecretKey: "",
		S3Region:    "us-central1",
		S3UseSSL:    true,
	}

	svc := NewStorageService(cfg)
	if svc == nil {
		t.Fatal("expected non-nil StorageService")
	}
	if svc.client != nil {
		t.Fatal("expected nil client when S3 config is empty")
	}
	if err := svc.EnsureBucket(context.Background()); err == nil {
		t.Fatal("expected error from EnsureBucket when storage is disabled")
	}
}

func TestNewStorageServiceGCSWithSSL(t *testing.T) {
	cfg := &config.Config{
		S3Endpoint:  "storage.googleapis.com",
		S3PublicURL: "https://storage.googleapis.com",
		S3Bucket:    "finsense-assets",
		S3AccessKey: "GOOGTESTKEY",
		S3SecretKey: "GOOGTESTSECRET",
		S3Region:    "us-central1",
		S3UseSSL:    true,
	}

	svc := NewStorageService(cfg)
	if svc == nil || svc.client == nil {
		t.Fatal("expected initialized S3 client for GCS endpoint")
	}
}

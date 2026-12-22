package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectEmptyDirectoryProducesDeterministicNoMediaReport(t *testing.T) {
	root := t.TempDir()
	service := NewInspectService()
	first, err := service.Inspect(context.Background(), InspectRequest{Directory: root})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	second, err := service.Inspect(context.Background(), InspectRequest{Directory: root})
	if err != nil {
		t.Fatalf("second Inspect() error = %v", err)
	}
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatal("inspection report is not deterministic")
	}
	if first.SchemaVersion != InspectionReportSchemaVersion {
		t.Fatalf("schema version = %d", first.SchemaVersion)
	}
	if first.Plan == nil {
		t.Fatal("expected a no-media processing plan")
	}
}

func TestInspectReportsUnknownAssetWithoutReadingItsContents(t *testing.T) {
	root := t.TempDir()
	secret := []byte("private session=do-not-copy")
	if err := os.WriteFile(filepath.Join(root, "opaque.bin"), secret, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := NewInspectService().Inspect(context.Background(), InspectRequest{Directory: root})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if len(report.Manifest.Assets) != 1 || report.Manifest.Assets[0].Path != "opaque.bin" {
		t.Fatalf("unexpected manifest: %#v", report.Manifest)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if contains := string(encoded); contains == "" || 
		containsSecret(contains, "do-not-copy") {
		t.Fatal("inspection report exposed arbitrary asset contents")
	}
}

func TestInspectRejectsInvalidRoot(t *testing.T) {
	_, err := NewInspectService().Inspect(context.Background(), InspectRequest{Directory: filepath.Join(t.TempDir(), "missing")})
	if err == nil {
		t.Fatal("expected invalid root error")
	}
}

func TestInspectHonorsCancellation(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "opaque.bin"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewInspectService().Inspect(ctx, InspectRequest{Directory: root})
	if err == nil || err != context.Canceled {
		t.Fatalf("Inspect() error = %v, want context.Canceled", err)
	}
}

func containsSecret(value, secret string) bool {
	return len(secret) > 0 && len(value) >= len(secret) && 
		stringContains(value, secret)
}

func stringContains(value, target string) bool {
	for i := 0; i+len(target) <= len(value); i++ {
		if value[i:i+len(target)] == target {
			return true
		}
	}
	return false
}

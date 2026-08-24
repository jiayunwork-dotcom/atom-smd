package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunD32Example(t *testing.T) {
	code := run([]string{"d32", filepath.Join("example", "water-orifice.json")})
	if code != 0 {
		t.Errorf("run d32 returned exit code %d, want 0", code)
	}
}

func TestRunD32MissingFile(t *testing.T) {
	code := run([]string{"d32", filepath.Join("example", "does-not-exist.json")})
	if code == 0 {
		t.Errorf("run d32 with missing file should be non-zero, got 0")
	}
}

func TestRunNoArgs(t *testing.T) {
	code := run([]string{})
	if code == 0 {
		t.Errorf("run with no args should be non-zero, got 0")
	}
}

func TestRunUnknownCommand(t *testing.T) {
	code := run([]string{"frobnicate"})
	if code == 0 {
		t.Errorf("unknown command should be non-zero, got 0")
	}
}

func TestVerifyExample(t *testing.T) {
	code := run([]string{"verify", filepath.Join("example", "water-orifice.json")})
	if code != 0 {
		t.Errorf("verify returned %d, want 0", code)
	}
}

func TestZeroPressureDropError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	content := `{"liquid":{"name":"water"},"diameter":0.5,"pressure_drop":0,"unit":"mm-bar"}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	code := run([]string{"d32", path})
	if code == 0 {
		t.Errorf("zero pressure drop should be non-zero, got 0")
	}
}

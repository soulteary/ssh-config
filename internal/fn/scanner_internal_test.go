package fn

import (
	"os"
	"strings"
	"testing"
)

func TestReadSingleConfigScannerErrorInternal(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "test_config_internal_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temporary file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	longLine := strings.Repeat("a", maxScannedConfigLine+1)
	content := "Host testhost\n" + longLine

	if _, err := tmpfile.WriteString(content); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}

	if err := tmpfile.Close(); err != nil {
		t.Fatalf("Failed to close temp file: %v", err)
	}

	if result := ReadSingleConfig(tmpfile.Name()); result != nil {
		t.Fatalf("Expected nil result when scanner error occurs, got: %v", result)
	}
}

func TestReadSSHConfigsWalkError(t *testing.T) {
	dir := t.TempDir()
	originalStat := stat
	t.Cleanup(func() { stat = originalStat })
	stat = func(path string) (os.FileInfo, error) {
		info, err := originalStat(path)
		if err == nil && path == dir {
			// Remove the directory after the initial stat, just before Walk opens it.
			if err := os.Remove(dir); err != nil {
				t.Fatal(err)
			}
		}
		return info, err
	}

	_, err := ReadSSHConfigs(dir)
	if err == nil || !strings.Contains(err.Error(), "failed to walk directory") {
		t.Fatalf("ReadSSHConfigs() error = %v, want a directory walk error", err)
	}
}

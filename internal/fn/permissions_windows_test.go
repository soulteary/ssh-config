package fn_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/soulteary/ssh-config/v3/internal/fn"
)

func TestReadOnlyConfigOnWindows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	const original = "Host example\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, 0600); err != nil {
			t.Error(err)
		}
	})

	content, err := fn.GetPathContent(path)
	if err != nil || string(content) != original {
		t.Fatalf("GetPathContent() = %q, %v", content, err)
	}
	if err := fn.Save(path, []byte("Host replacement\n")); err == nil {
		t.Fatal("Save() overwrote a read-only file")
	}
	content, err = os.ReadFile(path)
	if err != nil || string(content) != original {
		t.Fatalf("read-only file after Save() = %q, %v", content, err)
	}
}

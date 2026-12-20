//go:build !windows

package recording

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestInspectDirectorySkipsNamedPipes(t *testing.T) {
	root := t.TempDir()
	pipe := filepath.Join(root, "stream.pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skipf("named pipes are unavailable: %v", err)
	}

	manifest, err := InspectDirectory(root)
	if err != nil {
		t.Fatalf("InspectDirectory() error = %v", err)
	}
	if len(manifest.Assets) != 0 {
		t.Fatalf("named pipe was inventoried: %+v", manifest.Assets)
	}
	if _, err := os.Lstat(pipe); err != nil {
		t.Fatalf("inventory removed named pipe: %v", err)
	}
}

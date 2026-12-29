package portable

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPortable(t *testing.T) {
	system := System{}

	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}

	if system.SizeOnDisk(info) != 5 || system.IsLink(info) || !system.LastUsed(info).Equal(info.ModTime()) {
		t.Error("a plain file is not read as one")
	}

	if _, err := system.TrashContents(); !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("trash: %v, want it unsupported", err)
	}
}

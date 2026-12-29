//go:build windows

package windows

import (
	"bytes"
	"path/filepath"
	"testing"
)

// It looks at what would go on the clipboard, and leaves the user's alone.
func TestCutData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")

	data, err := cutData(path)
	if err != nil {
		t.Fatal(err)
	}

	files, err := data.Files()
	if err != nil || len(files) != 1 || files[0] != path {
		t.Errorf("files %q, %v, want %s", files, err, path)
	}

	effect, err := data.Read("Preferred DropEffect")
	if err != nil || !bytes.Equal(effect, []byte{2, 0, 0, 0}) {
		t.Errorf("drop effect %v, %v, want a move", effect, err)
	}
}

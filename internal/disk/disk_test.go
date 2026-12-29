package disk

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"gile/internal/platform"
	"gile/internal/platform/current"
)

func write(t *testing.T, size int, path ...string) {
	t.Helper()

	file := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(file, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

// link makes a junction on Windows, where symbolic links need special rights.
func link(t *testing.T, target, path string) {
	t.Helper()

	if runtime.GOOS != "windows" {
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}

		return
	}

	if out, err := exec.Command("cmd", "/c", "mklink", "/J", path, target).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v: %s", err, out)
	}
}

func TestScan(t *testing.T) {
	dir := t.TempDir()
	write(t, 100, dir, "small.txt")
	write(t, 3000, dir, "big", "inner", "video.mp4")
	write(t, 500, dir, "big", "notes.txt")

	// A link to a folder outside must not be followed.
	outside := t.TempDir()
	write(t, 9999, outside, "elsewhere.bin")

	link(t, outside, filepath.Join(dir, "link"))

	var progress Progress

	tree, err := Scan(context.Background(), dir, &progress)
	if err != nil {
		t.Fatal(err)
	}

	root := tree.Root()
	if root.Size() != 3600 || root.Files() != 3 || progress.Bytes.Load() != 3600 {
		t.Errorf("root has %d bytes in %d files, progress %d, want 3600 in 3", root.Size(), root.Files(), progress.Bytes.Load())
	}

	if len(root.Children()) != 2 || root.Children()[0].Name() != "big" {
		t.Fatalf("want big, then small.txt, got %d children", len(root.Children()))
	}

	inner := root.Children()[0].Children()[0]
	if want := filepath.Join(dir, "big", "inner"); inner.Path() != want {
		t.Errorf("path %s, want %s", inner.Path(), want)
	}

	// Remove changes the tree in memory, not the disk.
	inner.Remove()
	inner.Remove() // a second time changes nothing

	if root.Size() != 600 || root.Files() != 2 {
		t.Errorf("after Remove: %d bytes in %d files, want 600 in 2", root.Size(), root.Files())
	}
}

func TestLastUsedIsNotInTheFuture(t *testing.T) {
	dir := t.TempDir()
	write(t, 1, dir, "file")

	path := filepath.Join(dir, "file")
	future := time.Date(2106, 2, 7, 0, 0, 0, 0, time.UTC)

	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}

	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}

	if used := LastUsed(info); used.After(time.Now()) {
		t.Errorf("last used %v, in the future", used)
	}
}

func TestNamesAreKeptOnce(t *testing.T) {
	tree := NewTree("root")
	folders := tree.Add(tree.Root(), []Entry{{Name: "a", IsDir: true}, {Name: "b", IsDir: true}})

	for _, folder := range folders {
		tree.Add(folder, []Entry{{Name: "index.js", Size: 1}, {Name: "файл.txt", Size: 2}})
	}

	tree.AddUp()

	for _, folder := range tree.Root().Children() {
		files := folder.Children()
		if files[0].Name() != "файл.txt" || files[1].Name() != "index.js" {
			t.Errorf("%s has %s and %s", folder.Name(), files[0].Name(), files[1].Name())
		}
	}

	want := 4*lengthSize + len("a"+"b"+"index.js"+"файл.txt")
	if got := len(tree.names.text); got != want {
		t.Errorf("names take %d bytes, want %d", got, want)
	}
}

func TestScanErrors(t *testing.T) {
	if _, err := Scan(context.Background(), filepath.Join(t.TempDir(), "missing"), new(Progress)); err == nil {
		t.Error("scanning a missing folder did not fail")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := Scan(ctx, t.TempDir(), new(Progress)); !errors.Is(err, context.Canceled) {
		t.Errorf("a canceled scan returned %v", err)
	}
}

func TestCheckDeleteAnywhere(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{separator, filepath.Dir(home), home} {
		if CheckDelete(path) == nil {
			t.Errorf("%s may be deleted", path)
		}
	}
}

func TestDriveOf(t *testing.T) {
	outer := platform.Drive{Path: filepath.Join(separator, "disks")}
	inner := platform.Drive{Path: filepath.Join(outer.Path, "music")}
	drives := []platform.Drive{outer, inner}

	song := filepath.Join(inner.Path, "song.mp3")
	if drive, ok := DriveOf(drives, song); !ok || drive != inner {
		t.Errorf("%s is on %+v, want %+v", song, drive, inner)
	}

	elsewhere := filepath.Join(separator, "elsewhere")
	if drive, ok := DriveOf(drives, elsewhere); ok {
		t.Errorf("%s is on %+v, want no drive", elsewhere, drive)
	}
}

func TestDrives(t *testing.T) {
	drives := current.System().Drives()
	if len(drives) == 0 {
		t.Fatal("no drives")
	}

	for _, drive := range drives {
		if drive.Total < 0 || drive.Used() < 0 {
			t.Errorf("drive %+v", drive)
		}
	}
}

func TestFormatSize(t *testing.T) {
	bm := map[int64]string{
		0:       "0 B",
		1023:    "1023 B",
		1536:    "1.5 KB",
		5 << 30: "5.0 GB",
		3 << 40: "3.0 TB",
		2 << 50: "2048.0 TB",
	}

	for bytes, want := range bm {
		if got := FormatSize(bytes); got != want {
			t.Errorf("FormatSize(%d) = %s, want %s", bytes, got, want)
		}
	}
}

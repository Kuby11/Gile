package disk

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMarkUnused(t *testing.T) {
	limit := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	before, after := limit.AddDate(0, -1, 0), limit.AddDate(0, 1, 0)

	tree := NewTree(`D:\`)
	top := tree.Add(tree.Root(), []Entry{
		{Name: "old.zip", Size: 100, LastUsed: before},
		{Name: "driver.sys", Size: 100, LastUsed: before},
		{Name: "Videos", IsDir: true},
		{Name: ".git", IsDir: true},
		{Name: "Windows", IsDir: true},
		{Name: "AppData", IsDir: true},
		{Name: "$RECYCLE.BIN", IsDir: true},
	})

	for _, folder := range top[2:] {
		tree.Add(folder, []Entry{
			{Name: "old.mp4", Size: 100, LastUsed: before},
			{Name: "new.mp4", Size: 100, LastUsed: after},
		})
	}

	tree.AddUp()

	unused := MarkUnused(tree, limit, 100)
	if len(unused) != 2 || unused[0].Path() != `D:\Videos\old.mp4` || unused[1].Path() != `D:\old.zip` {
		t.Fatalf("unused: %d files, want old.mp4 and old.zip", len(unused))
	}

	if !unused[0].IsUnused() || top[1].IsUnused() {
		t.Error("the marks are not on the files returned")
	}

	if got := MarkUnused(tree, limit, 101); len(got) != 0 || unused[0].IsUnused() {
		t.Error("files smaller than the minimum are still marked")
	}

	inside := NewTree(`C:\Windows\Fonts`)
	inside.Add(inside.Root(), []Entry{{Name: "a.ttf", Size: 100, LastUsed: before}})
	inside.AddUp()

	if got := MarkUnused(inside, limit, 0); len(got) != 0 {
		t.Error("a scan inside a program folder found unused files")
	}
}

func TestCheckDelete(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{`C:\`, `D:\`, `C:\Windows`, `c:\windows\System32`, `C:\Program Files\App`, filepath.Dir(home), home} {
		if CheckDelete(path) == nil {
			t.Errorf("%s may be deleted", path)
		}
	}

	for _, path := range []string{filepath.Join(home, "Downloads"), `D:\Videos`, `D:\Backup\Windows`} {
		if err := CheckDelete(path); err != nil {
			t.Errorf("%s may not be deleted: %v", path, err)
		}
	}
}

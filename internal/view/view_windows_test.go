package view

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"gile/internal/cleaner"
	"gile/internal/config"
	"gile/internal/disk"
)

// testApp is an app with a window in memory. It has scanned a small made-up
// tree, does its work at once, and only notes what it would delete.
type testApp struct {
	*App
	*ui.Tester

	t       *testing.T
	trashed []string
	erased  []string
}

func newTestApp(t *testing.T) *testApp {
	t.Setenv("AppData", t.TempDir()) // for the settings and the log

	test := &testApp{App: New(config.Default()), t: t}
	test.inBackground = func(work func() func()) { work()() }

	test.trash = func(path string) error {
		test.trashed = append(test.trashed, path)

		return nil
	}

	test.erase = func(path string) error {
		test.erased = append(test.erased, path)

		return nil
	}

	longAgo := time.Now().AddDate(-2, 0, 0)

	tree := disk.NewTree(`D:\Data`)
	top := tree.Add(tree.Root(), []disk.Entry{
		{Name: "Films", IsDir: true},
		{Name: "new.txt", Size: 10 << 20, LastUsed: time.Now()},
	})
	tree.Add(top[0], []disk.Entry{{Name: "old.mp4", Size: 100 << 20, LastUsed: longAgo}})
	tree.AddUp()

	test.disk.progress = new(disk.Progress)
	test.disk.show(tree, time.Second)
	test.findUnused()
	test.Tester = ui.NewTester(test.View, 1000, 760)

	return test
}

func (test *testApp) click(labels ...string) {
	test.t.Helper()

	for _, label := range labels {
		if err := test.Click(label); err != nil {
			test.t.Fatalf("%v, texts %q", err, test.Texts())
		}
	}
}

func (test *testApp) choose(item string) {
	test.t.Helper()

	if err := test.ChooseMenuItem(item); err != nil {
		test.t.Fatalf("%v, menu %q", err, test.Menu())
	}
}

func TestTree(t *testing.T) {
	test := newTestApp(t)

	for _, text := range []string{`D:\Data`, "110.0 MB", "Films", "100.0 MB", "91%", "new.txt"} {
		if !test.HasText(text) {
			t.Errorf("no %q in %q", text, test.Texts())
		}
	}
}

func TestClickOpensMenu(t *testing.T) {
	test := newTestApp(t)
	test.click("new.txt")

	want := []string{"Open", "Show in Explorer", "Cut", "Copy", "Copy path", "Delete…", "Delete for good…", "Properties"}
	for _, item := range want {
		if !slices.Contains(test.Menu(), item) {
			t.Errorf("no %q in the menu %q", item, test.Menu())
		}
	}

	if slices.Contains(test.Menu(), "Paste") || slices.Contains(test.Menu(), "Scan only this folder") {
		t.Errorf("the menu of a file is %q", test.Menu())
	}
}

func TestRightClickOpensMenu(t *testing.T) {
	test := newTestApp(t)

	if err := test.RightClick("new.txt"); err != nil {
		t.Fatal(err)
	}

	if !slices.Contains(test.Menu(), "Copy path") {
		t.Errorf("menu %q after a right click", test.Menu())
	}
}

func TestDeleteFromMenu(t *testing.T) {
	test := newTestApp(t)
	test.click("Films")
	test.choose("Delete…")
	test.click("Cancel")

	if len(test.trashed) != 0 {
		t.Fatalf("trashed %q after Cancel", test.trashed)
	}

	test.click("Films")
	test.choose("Delete…")
	test.click("Move to Recycle Bin")

	if !slices.Equal(test.trashed, []string{`D:\Data\Films`}) || len(test.erased) != 0 {
		t.Errorf("trashed %q, erased %q", test.trashed, test.erased)
	}

	if test.HasText("Films") || test.disk.tree.Root().Size() != 10<<20 {
		t.Errorf("the tree still has Films, %d bytes", test.disk.tree.Root().Size())
	}
}

func TestDeleteForGood(t *testing.T) {
	test := newTestApp(t)
	test.click("new.txt")
	test.choose("Delete for good…")

	if len(test.erased) != 0 {
		t.Fatal("erased without asking")
	}

	test.click("Delete for good")

	if !slices.Equal(test.erased, []string{`D:\Data\new.txt`}) || len(test.trashed) != 0 {
		t.Errorf("erased %q, trashed %q", test.erased, test.trashed)
	}
}

func TestDeleteFails(t *testing.T) {
	test := newTestApp(t)
	test.trash = func(string) error { return errors.New("in use") }
	test.click("new.txt")
	test.choose("Delete…")
	test.click("Move to Recycle Bin")

	if !test.HasText("1 item could not be deleted: in use") || test.disk.tree.Root().Size() != 110<<20 {
		t.Errorf("texts %q", test.Texts())
	}
}

func TestRootCannotBeDeleted(t *testing.T) {
	test := newTestApp(t)

	if test.canDelete(test.disk.tree.Root()) {
		t.Error("the scanned folder itself can be deleted")
	}

	windows := disk.NewTree(`C:\Windows`)
	inside := windows.Add(windows.Root(), []disk.Entry{{Name: "System32", IsDir: true}})

	if test.canDelete(inside[0]) {
		t.Error("a folder of Windows can be deleted")
	}
}

func TestClickInSpaceMap(t *testing.T) {
	test := newTestApp(t)

	mapBox, ok := test.Access("Space map")
	if !ok {
		t.Fatal("no space map")
	}

	// The film takes most of the map, its middle included.
	x := mapBox.Bounds.X + mapBox.Bounds.W/3
	y := mapBox.Bounds.Y + mapBox.Bounds.H/2
	test.ClickAt(x, y)

	if !slices.Contains(test.Menu(), "Copy path") {
		t.Fatalf("menu %q after a click in the map", test.Menu())
	}

	if test.menu.node.Name() != "old.mp4" {
		t.Errorf("the menu is for %s, want old.mp4", test.menu.node.Name())
	}

	test.CloseMenu()
	test.Frame()

	selected := test.disk.selectedNode()
	if selected.IsNone() || selected.Name() != "old.mp4" || !test.HasText("old.mp4") {
		t.Errorf("the tree does not show the file clicked in the map, texts %q", test.Texts())
	}
}

func TestUnusedFiles(t *testing.T) {
	test := newTestApp(t)
	test.click("Unused files")

	if !test.HasText("old.mp4") || test.HasText("new.txt") {
		t.Errorf("texts %q, want only old.mp4", test.Texts())
	}

	test.click("Select old.mp4", "Delete 100.0 MB…", "Move to Recycle Bin")

	if !slices.Equal(test.trashed, []string{`D:\Data\Films\old.mp4`}) || len(test.unused.files) != 0 {
		t.Errorf("trashed %q, %d files left", test.trashed, len(test.unused.files))
	}
}

// The caches are made up, without files, so that there is nothing to delete.
func TestCleanUp(t *testing.T) {
	test := newTestApp(t)
	test.caches.isAdmin = false
	test.caches.rows = []cacheRow{
		{cache: cleaner.Cache{Group: "Browsers", Name: "Test browser", Browser: "Test browser", Option: "Cache"}, size: 7 << 20},
		{cache: cleaner.Cache{Group: "Browsers", Name: "Test browser cookies", Browser: "Test browser", Option: "Cookies"}, size: 5 << 20},
		{cache: cleaner.Cache{Group: "System", Name: "Test system", NeedsAdmin: true}, size: 5 << 20},
	}
	test.click("Clean up")

	locked, ok := test.AccessByRole(ui.RoleCheckBox, "Test system")
	if !ok || !locked.Disabled {
		t.Error("a cache that needs an administrator can be ticked without")
	}

	test.click("Test browser cookies", "Clean 5.0 MB…")

	if !test.HasText("Clean 5.0 MB?") {
		t.Errorf("it does not ask first, texts %q", test.Texts())
	}
}

func TestAutoCleanSettings(t *testing.T) {
	test := newTestApp(t)
	settings := &test.cfg.AutoClean
	settings.Rules = []config.Rule{{Folder: `D:\Downloads`, Days: 30}, {Folder: `C:\Windows`, Days: 30}}

	test.click("Auto clean")

	if save, ok := test.AccessByRole(ui.RoleButton, "Save"); !ok || !save.Disabled {
		t.Error(`a rule for C:\Windows can be saved`)
	}

	settings.Rules = settings.Rules[:1]

	test.Frame()
	test.click("Empty it", "Remove")

	if len(settings.Rules) != 0 || !slices.Contains(settings.Caches, "Recycle Bin") {
		t.Errorf("settings %+v", settings)
	}
}

func TestScan(t *testing.T) {
	test := newTestApp(t)
	test.disk.target = t.TempDir()
	test.Frame()
	test.click("Scan")

	if test.disk.tree == nil || test.disk.tree.Root().Name() != test.disk.target || test.disk.isScanning() {
		t.Errorf("no tree of %s", test.disk.target)
	}
}

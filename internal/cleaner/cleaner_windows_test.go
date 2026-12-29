package cleaner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"gile/internal/config"
)

// These tests clean only folders they make themselves. Never call Clean on
// what Caches returns, nor Run with the names of real caches: they would clear
// the caches of the computer the tests run on.

// write makes a file of 100 bytes that was last used some days ago.
func write(t *testing.T, daysAgo int, path ...string) string {
	t.Helper()

	file := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(file, make([]byte, 100), 0o644); err != nil {
		t.Fatal(err)
	}

	setAge(t, file, daysAgo)

	return file
}

// setAge sets all the dates of a file or folder, its creation included.
func setAge(t *testing.T, path string, daysAgo int) {
	t.Helper()

	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}

	handle, err := windows.CreateFile(name, windows.FILE_WRITE_ATTRIBUTES, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		t.Fatal(err)
	}

	defer windows.CloseHandle(handle)

	when := windows.NsecToFiletime(time.Now().AddDate(0, 0, -daysAgo).UnixNano())
	if err := windows.SetFileTime(handle, &when, &when, &when); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)

	return err == nil
}

func TestCleanCache(t *testing.T) {
	dir := t.TempDir()
	old := write(t, 10, dir, "old.tmp")
	nested := write(t, 10, dir, "sub", "old.tmp")
	setAge(t, filepath.Dir(nested), 10)
	recent := write(t, 0, dir, "recent.tmp")

	// What a junction leads to is not part of the cache.
	outside := t.TempDir()
	precious := write(t, 10, outside, "precious.doc")

	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(dir, "link"), outside).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v: %s", err, out)
	}

	cache := folders{dir}
	if size := cache.Size(); size != 200 {
		t.Fatalf("size %d, want 200", size)
	}

	if got, want := cache.Clean(), (Result{Files: 2, Bytes: 200}); got != want {
		t.Errorf("cleaned %+v, want %+v", got, want)
	}

	if exists(old) || exists(filepath.Dir(nested)) {
		t.Error("old files or their empty folder are still there")
	}

	if !exists(recent) || !exists(precious) || !exists(dir) {
		t.Error("deleted a recent file, a file behind a junction, or the cache's own folder")
	}
}

func TestRelativeFolderIsSkipped(t *testing.T) {
	// Folders are relative when an environment variable is not set.
	t.Chdir(t.TempDir())
	write(t, 10, "go-build", "file")

	if size := (folders{"go-build"}).Size(); size != 0 {
		t.Errorf("found %d bytes in a relative folder", size)
	}
}

func TestTempFolderMustNotBeADrive(t *testing.T) {
	t.Setenv("TMP", `D:\`)
	t.Setenv("TEMP", `D:\`)

	for _, cache := range Caches() {
		if cache.Name == "Temporary files" {
			t.Error("a whole drive counts as temporary files")
		}
	}
}

func TestCachesOfThisComputer(t *testing.T) {
	dir := t.TempDir()
	for _, variable := range []string{"LOCALAPPDATA", "APPDATA", "ProgramData", "SystemRoot"} {
		t.Setenv(variable, dir)
	}

	write(t, 10, dir, "Google", "Chrome", "User Data", "Profile 1", "Code Cache", "js", "script")
	write(t, 0, dir, "Google", "Chrome", "User Data", "Profile 1", "Network", "Cookies")
	write(t, 0, dir, "zen", "Profiles", "abc.default", "cookies.sqlite")
	write(t, 0, dir, "zen", "Profiles", "abc.default", "places.sqlite") // bookmarks
	write(t, 10, dir, "discord", "Cache", "Cache_Data", "f_000001")
	write(t, 10, dir, "discord", "Local Storage", "settings") // not a cache

	sizes := map[string]int64{}
	names := map[string]bool{}

	for _, cache := range Caches() {
		if names[cache.Name] {
			t.Errorf("two caches are named %s, by which the settings know them", cache.Name)
		}

		names[cache.Name] = true

		if _, isTrash := cache.store.(trash); !isTrash {
			sizes[cache.Name] = cache.Size()
		}
	}

	if sizes["Google Chrome"] != 100 || sizes["Desktop apps"] != 100 {
		t.Errorf("sizes %v, want 100 bytes for Chrome and for desktop apps", sizes)
	}

	if sizes["Google Chrome cookies"] != 100 || sizes["Zen cookies"] != 100 {
		t.Errorf("sizes %v, want 100 bytes for the cookies of Chrome and Zen, however recent", sizes)
	}

	if names["Google Chrome history"] || names["Zen history"] || names["Zen"] {
		t.Errorf("caches %v, want only options that have files", names)
	}

	if names["Mozilla Firefox"] || !names["Recycle Bin"] {
		t.Errorf("caches %v, want no Firefox, which is not installed, and the Recycle Bin", names)
	}
}

func TestCleanDatabases(t *testing.T) {
	dir := t.TempDir()
	cookies := write(t, 0, dir, "Default", "Cookies")
	journal := write(t, 0, dir, "Default", "Cookies-journal")
	bookmarks := write(t, 0, dir, "Default", "Bookmarks")

	store := databases{filepath.Join(dir, "*", "Cookies")}

	// A running browser has its files open.
	open, err := os.Open(cookies)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := store.Clean(), (Result{Failed: 1}); got != want || !exists(journal) {
		t.Errorf("while open: cleaned %+v, want %+v and the journal kept", got, want)
	}

	open.Close()

	if got, want := store.Clean(), (Result{Files: 2, Bytes: 200}); got != want {
		t.Errorf("cleaned %+v, want %+v", got, want)
	}

	if exists(cookies) || exists(journal) || !exists(bookmarks) {
		t.Error("the cookies are still there, or the bookmarks are gone")
	}
}

func TestRunRules(t *testing.T) {
	// Not in the temporary folder, which is in AppData, where rules do not go.
	dir, err := os.MkdirTemp(".", "test-")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { os.RemoveAll(dir) })

	folder, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}

	old := write(t, 40, folder, "sub", "old.zip")
	inUse := write(t, 40, folder, "in-use.zip")
	write(t, 5, folder, "recent.zip")
	write(t, 40, folder, ".git", "pack")

	var trashed []string

	report := Run(config.AutoClean{Rules: []config.Rule{
		{Folder: folder, Days: 30},
		{Folder: `C:\Windows`, Days: 30},
	}}, func(path string) error { // only notes what it is given
		if path == inUse {
			return errors.New("in use")
		}

		trashed = append(trashed, path)

		return nil
	})

	if !slices.Equal(trashed, []string{old}) {
		t.Errorf("trashed %q, want only %s", trashed, old)
	}

	if want := (Result{Files: 1, Bytes: 100, Failed: 1}); report.Recycled != want || report.Deleted != (Result{}) {
		t.Errorf("report %+v", report)
	}

	if len(report.Problems) != 1 || !strings.Contains(report.Problems[0], `C:\Windows`) {
		t.Errorf("problems %q, want the rule for Windows refused", report.Problems)
	}
}

func TestCheckRule(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	for _, rule := range []config.Rule{
		{Folder: "", Days: 30}, {Folder: "Downloads", Days: 30}, {Folder: `D:\Videos`, Days: 0},
		{Folder: `C:\`, Days: 30}, {Folder: home, Days: 30}, {Folder: filepath.Join(home, "AppData", "Local"), Days: 30},
	} {
		if CheckRule(rule) == nil {
			t.Errorf("rule %+v is allowed", rule)
		}
	}

	if err := CheckRule(config.Rule{Folder: filepath.Join(home, "Downloads"), Days: 30}); err != nil {
		t.Errorf("a rule for Downloads: %v", err)
	}
}

func TestLog(t *testing.T) {
	t.Setenv("AppData", t.TempDir())

	if last := LastRun(); last != "" {
		t.Errorf("last run %q before the first", last)
	}

	for _, bytes := range []int64{1 << 20, 2 << 20} {
		if err := WriteLog(Report{Deleted: Result{Bytes: bytes}}); err != nil {
			t.Fatal(err)
		}
	}

	if last := LastRun(); !strings.Contains(last, "Deleted 2.0 MB") {
		t.Errorf("last run %q", last)
	}
}

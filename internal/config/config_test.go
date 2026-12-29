package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// useTempDir keeps the tests away from the user's settings on every system.
func useTempDir(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	for _, variable := range []string{"AppData", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(variable, dir)
	}
}

func TestSaveAndLoad(t *testing.T) {
	useTempDir(t)

	if cfg, err := Load(); err != nil || !reflect.DeepEqual(cfg, Default()) {
		t.Errorf("before the first save: %+v, %v", cfg, err)
	}

	want := Default()
	want.AutoClean.Enabled = true
	want.AutoClean.Caches = []string{} // the user unticked them all
	want.AutoClean.Rules = []Rule{{Folder: `D:\Downloads`, Days: 30}}

	if err := Save(want); err != nil {
		t.Fatal(err)
	}

	if got, err := Load(); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("loaded %+v, %v, want %+v", got, err, want)
	}
}

func TestLoadFromOldFolder(t *testing.T) {
	useTempDir(t)

	want := Default()
	want.Unused.Days = 190

	if err := Save(want); err != nil {
		t.Fatal(err)
	}

	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Rename(dir, filepath.Join(filepath.Dir(dir), "SpaceAnalyzer")); err != nil {
		t.Fatal(err)
	}

	if got, err := Load(); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("loaded %+v, %v, want the old settings %+v", got, err, want)
	}
}

func TestLoadBroken(t *testing.T) {
	useTempDir(t)

	if err := Save(Default()); err != nil {
		t.Fatal(err)
	}

	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(); err == nil {
		t.Error("broken settings loaded without an error")
	}
}

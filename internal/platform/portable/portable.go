package portable

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"gile/internal/platform"
)

type System struct{}

func (System) Info() platform.Info {
	return platform.Info{
		Name:        runtime.GOOS,
		FileManager: "File Manager",
		Trash:       "Trash",
	}
}

func (System) Drives() []platform.Drive {
	return []platform.Drive{{Path: string(filepath.Separator)}}
}

func (System) IsLink(info fs.FileInfo) bool {
	return info.Mode()&fs.ModeSymlink != 0
}

func (System) SizeOnDisk(info fs.FileInfo) int64 {
	return info.Size()
}

func (System) LastUsed(info fs.FileInfo) time.Time {
	return info.ModTime()
}

// SystemNames covers the usual folders of both Linux and macOS.
func (System) SystemNames() []string {
	return []string{
		"applications",
		"bin",
		"boot",
		"dev",
		"etc",
		"lib",
		"lib32",
		"lib64",
		"library",
		"nix",
		"opt",
		"private",
		"proc",
		"root",
		"run",
		"sbin",
		"snap",
		"srv",
		"sys",
		"system",
		"usr",
		"var",
	}
}

func (System) ProgramFolders() []string {
	return []string{"node_modules", "steamapps"}
}

func (System) Browsers() []platform.Browser {
	return nil
}

func (System) Caches() []platform.Cache {
	return nil
}

func (System) TrashContents() (platform.Contents, error) {
	return platform.Contents{}, errors.ErrUnsupported
}

func (System) EmptyTrash() error {
	return errors.ErrUnsupported
}

func (System) CutFile(string) error {
	return errors.ErrUnsupported
}

func (System) ShowProperties(string) error {
	return errors.ErrUnsupported
}

func (System) IsAdmin() bool {
	return os.Geteuid() == 0
}

func (System) StartAsAdmin() error {
	return errors.ErrUnsupported
}

func (System) Schedule(platform.Task) error {
	return errors.ErrUnsupported
}

func (System) Unschedule() error {
	return errors.ErrUnsupported
}

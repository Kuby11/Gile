//go:build windows

package windows

import (
	"io/fs"
	"syscall"
	"time"

	"golang.org/x/sys/windows"

	"gile/internal/platform"
)

func (System) Drives() []platform.Drive {
	letters, err := windows.GetLogicalDrives() // a bit for each letter
	if err != nil {
		return nil
	}

	var drives []platform.Drive

	for i := range 26 {
		exists := letters&(1<<i) != 0
		if !exists {
			continue
		}

		letter := string(rune('A' + i))

		drive, err := readDrive(letter + `:\`)
		if err != nil {
			continue // an empty card reader, for one
		}

		drives = append(drives, drive)
	}

	return drives
}

func readDrive(path string) (platform.Drive, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return platform.Drive{}, err
	}

	var free, total uint64
	if err := windows.GetDiskFreeSpaceEx(name, &free, &total, nil); err != nil {
		return platform.Drive{}, err
	}

	return platform.Drive{Path: path, Total: int64(total), Free: int64(free)}, nil
}

// IsLink also finds junctions, which are folders that lead to another one.
func (System) IsLink(info fs.FileInfo) bool {
	if info.Mode()&fs.ModeSymlink != 0 {
		return true
	}

	// Go does not call a junction a folder, though it has the attribute of one.
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	hasFolderAttribute := ok && data.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0

	return hasFolderAttribute && !info.IsDir()
}

// SizeOnDisk is 0 for online-only files, as those of OneDrive.
func (System) SizeOnDisk(info fs.FileInfo) int64 {
	const recallOnDataAccess = 0x400000

	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if ok && data.FileAttributes&recallOnDataAccess != 0 {
		return 0
	}

	return info.Size()
}

// LastUsed counts creation too, because a file copied or downloaded today can
// keep the older dates of the original.
func (System) LastUsed(info fs.FileInfo) time.Time {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return info.ModTime()
	}

	opened := data.LastAccessTime.Nanoseconds()
	changed := data.LastWriteTime.Nanoseconds()
	created := data.CreationTime.Nanoseconds()

	return time.Unix(0, max(opened, changed, created))
}

func (System) SystemNames() []string {
	return []string{
		"$recycle.bin",
		"boot",
		"efi",
		"hiberfil.sys",
		"pagefile.sys",
		"program files",
		"program files (x86)",
		"programdata",
		"recovery",
		"swapfile.sys",
		"system volume information",
		"windows",
	}
}

func (System) ProgramFolders() []string {
	return []string{
		"appdata",
		"node_modules",
		"perflogs",
		"steamapps",
		"windowsapps",
	}
}

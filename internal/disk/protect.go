package disk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gile/internal/platform"
	"gile/internal/platform/current"
)

const separator = string(filepath.Separator)

// CheckDelete returns an error for what must not be deleted: a whole drive,
// something the system needs, or a folder that holds the user's home folder.
func CheckDelete(path string) error {
	system := current.System()

	path = filepath.Clean(path)
	inDrive := strings.TrimPrefix(path, filepath.VolumeName(path))
	inDrive = strings.Trim(inDrive, separator)

	if inDrive == "" {
		return errors.New("this is a whole drive")
	}

	topName, _, _ := strings.Cut(strings.ToLower(inDrive), separator)
	if slices.Contains(system.SystemNames(), topName) {
		return fmt.Errorf("%s or installed programs need this", system.Info().Name)
	}

	home, err := os.UserHomeDir()
	if err == nil && contains(path, home) {
		return errors.New("this holds your whole user folder")
	}

	return nil
}

func DriveOf(drives []platform.Drive, path string) (platform.Drive, bool) {
	var found platform.Drive

	// One drive can be a folder of another: the longest path is the innermost.
	for _, drive := range drives {
		if contains(drive.Path, path) && len(drive.Path) > len(found.Path) {
			found = drive
		}
	}

	return found, found.Path != ""
}

// contains ignores case, as most systems do. On others, that only makes
// CheckDelete refuse more.
func contains(folder, path string) bool {
	relative, err := filepath.Rel(strings.ToLower(folder), strings.ToLower(path))
	if err != nil {
		return false
	}

	isOutside := relative == ".." || strings.HasPrefix(relative, ".."+separator)

	return !isOutside
}

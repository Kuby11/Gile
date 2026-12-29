package cleaner

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"gile/internal/disk"
)

// keepRecent protects files that a running program may still need: a cache
// keeps what was used within this time.
const keepRecent = 24 * time.Hour

type folders []string // patterns for filepath.Glob

func (f folders) exist() bool {
	return len(findAll(f)) > 0
}

func (f folders) Size() int64 {
	var size int64

	f.walk(func(_ string, info fs.FileInfo) {
		if !info.IsDir() {
			size += info.Size()
		}
	})

	return size
}

// Clean also deletes the folders it leaves empty.
func (f folders) Clean() Result {
	var (
		result     Result
		subfolders []string
	)

	f.walk(func(path string, info fs.FileInfo) {
		if info.IsDir() {
			subfolders = append(subfolders, path)

			return
		}

		if err := os.Remove(path); err != nil {
			result.Failed++

			return
		}

		result.Files++
		result.Bytes += info.Size()
	})

	// The inner folders come last, so go backwards. Remove fails for a folder
	// that still holds something, which is what we want.
	for _, subfolder := range slices.Backward(subfolders) {
		_ = os.Remove(subfolder)
	}

	return result
}

// walk visits the files and subfolders that were not used recently. It does not
// follow links, nor visit the top folders themselves.
func (f folders) walk(visit func(path string, info fs.FileInfo)) {
	limit := time.Now().Add(-keepRecent)

	for _, top := range findAll(f) {
		_ = filepath.WalkDir(top, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || path == top {
				return nil // go on with the rest
			}

			isFile := entry.Type().IsRegular()
			if !isFile && !entry.IsDir() {
				return nil // a link
			}

			info, err := entry.Info()
			if err != nil {
				return nil
			}

			if lastUsed(info).Before(limit) {
				visit(path, info)
			}

			return nil
		})
	}
}

// lastUsed returns when a file was last used, or when a folder was last changed:
// only reading a folder, as walk does, already counts as using it.
func lastUsed(info fs.FileInfo) time.Time {
	if info.IsDir() {
		return info.ModTime()
	}

	return disk.LastUsed(info)
}

func findAll(patterns []string) []string {
	var found []string

	for _, pattern := range patterns {
		if !filepath.IsAbs(pattern) {
			continue // an environment variable it is made of is not set
		}

		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		found = append(found, matches...)
	}

	return found
}

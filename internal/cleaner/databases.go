package cleaner

import (
	"os"
	"slices"
)

// databases is a store of single files, given as patterns for filepath.Glob. It
// is for the data of browsers, which is cleaned however recent it is.
//
// Windows refuses to delete a file that a running browser has open. A system
// that allows it needs a check here that the browser is closed.
type databases []string

func (d databases) exist() bool {
	return len(findAll(d)) > 0
}

func (d databases) Size() int64 {
	var size int64

	for _, path := range findAll(d) {
		for _, part := range slices.Concat([]string{path}, companions(path)) {
			size += fileSize(part)
		}
	}

	return size
}

func (d databases) Clean() Result {
	var result Result

	for _, path := range findAll(d) {
		// The companions of a database that stays are still needed.
		if !result.remove(path) {
			continue
		}

		for _, companion := range companions(path) {
			if _, err := os.Lstat(companion); err == nil {
				result.remove(companion)
			}
		}
	}

	return result
}

// companions are the files in which SQLite keeps unfinished changes.
func companions(path string) []string {
	return []string{path + "-journal", path + "-wal", path + "-shm"}
}

func (r *Result) remove(path string) bool {
	size := fileSize(path)

	if err := os.Remove(path); err != nil {
		r.Failed++

		return false
	}

	r.Files++
	r.Bytes += size

	return true
}

func fileSize(path string) int64 {
	info, err := os.Lstat(path)
	if err != nil {
		return 0
	}

	return info.Size()
}

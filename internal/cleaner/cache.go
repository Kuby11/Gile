// Package cleaner clears caches, browser data and the trash, and applies the
// user's automatic cleaning rules.
package cleaner

import (
	"os"

	"gile/internal/disk"
	"gile/internal/platform"
	"gile/internal/platform/current"
)

// GroupBrowsers is the group of the caches that have a Browser.
const GroupBrowsers = "Browsers"

// Cache is something to clean. The settings know it by its name.
type Cache struct {
	Group       string
	Name        string
	Description string
	NeedsAdmin  bool

	// A browser has several caches, one for each option.
	Browser string
	Option  string

	store
}

type store interface {
	Size() int64
	Clean() Result // deletes for good
}

type fileStore interface {
	store
	exist() bool // on this computer
}

type Result struct {
	Files  int
	Bytes  int64
	Failed int // files that could not be removed, usually because they are in use
}

func (r *Result) add(other Result) {
	r.Files += other.Files
	r.Bytes += other.Bytes
	r.Failed += other.Failed
}

// Caches returns what can be cleaned on this computer: caches of programs that
// are not installed are left out.
func Caches() []Cache {
	system := current.System()

	var caches []Cache

	for _, browser := range system.Browsers() {
		caches = append(caches, browserCaches(browser)...)
	}

	if folder := os.TempDir(); isSafeTempFolder(folder) {
		caches = append(caches, Cache{
			Group:       string(platform.SystemCaches),
			Name:        "Temporary files",
			Description: "Left behind by programs and installers",
			store:       folders{folder},
		})
	}

	for _, cache := range system.Caches() {
		store := folders(cache.Folders)
		for _, profile := range cache.ChromiumProfiles {
			store = append(store, inFolder(profile, chromiumCacheFolders)...)
		}

		if store.exist() {
			caches = append(caches, Cache{
				Group:       string(cache.Group),
				Name:        cache.Name,
				Description: cache.Description,
				NeedsAdmin:  cache.NeedsAdmin,
				store:       store,
			})
		}
	}

	if _, err := system.TrashContents(); err == nil {
		name := system.Info().Trash
		caches = append(caches, Cache{
			Group:       name,
			Name:        name,
			Description: "Everything you deleted, on all drives. You cannot restore it afterwards",
			store:       trash{system},
		})
	}

	return caches
}

// isSafeTempFolder guards against a TEMP variable set to a place that holds
// more than temporary files, such as a drive.
func isSafeTempFolder(folder string) bool {
	return disk.CheckDelete(folder) == nil
}

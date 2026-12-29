package cleaner

import (
	"path/filepath"

	"gile/internal/platform"
)

// What is in a profile of Chromium, the engine of most browsers and of many
// desktop apps.
var (
	chromiumCacheFolders = []string{
		filepath.Join("Cache", "Cache_Data"),
		"Code Cache",
		"GPUCache",
		"DawnGraphiteCache",
		"DawnWebGPUCache",
		"GrShaderCache",
		"ShaderCache",
	}

	chromiumOfflineFolders = []string{
		filepath.Join("Service Worker", "CacheStorage"),
		filepath.Join("Service Worker", "ScriptCache"),
	}

	chromiumCookies = []string{
		filepath.Join("Network", "Cookies"),
		"Cookies", // older versions
	}

	chromiumHistory = []string{"History", "Top Sites", "Visited Links"}
)

// What is in a profile of Firefox. Its history is left out: it shares a file
// with the bookmarks.
var (
	firefoxCacheFolders = []string{"cache2", "startupCache"}
	firefoxCookies      = []string{"cookies.sqlite"}
)

func browserCaches(browser platform.Browser) []Cache {
	var caches []Cache

	add := func(option, name string, files fileStore) {
		if !files.exist() {
			return
		}

		caches = append(caches, Cache{
			Group:   GroupBrowsers,
			Name:    name,
			Browser: browser.Name,
			Option:  option,
			store:   files,
		})
	}

	cache := func(names []string) folders { return inProfiles(browser.CacheFolder, names) }
	data := func(names []string) []string { return inProfiles(browser.DataFolder, names) }

	switch browser.Engine {
	case platform.Chromium:
		add("Cache", browser.Name, cache(chromiumCacheFolders))
		add("Offline websites", browser.Name+" offline websites", folders(data(chromiumOfflineFolders)))
		add("Cookies", browser.Name+" cookies", databases(data(chromiumCookies)))
		add("History", browser.Name+" history", databases(data(chromiumHistory)))

	case platform.Firefox:
		add("Cache", browser.Name, cache(firefoxCacheFolders))
		add("Cookies", browser.Name+" cookies", databases(data(firefoxCookies)))
	}

	return caches
}

// inProfiles returns the paths of names in every profile in a folder. The
// folder can be a profile too, as that of Opera.
func inProfiles(folder string, names []string) []string {
	anyProfile := filepath.Join(folder, "*")

	return append(inFolder(folder, names), inFolder(anyProfile, names)...)
}

func inFolder(folder string, names []string) []string {
	var paths []string

	for _, name := range names {
		paths = append(paths, filepath.Join(folder, name))
	}

	return paths
}

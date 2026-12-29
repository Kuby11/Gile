//go:build windows

package windows

import (
	"os"
	"path/filepath"

	"gile/internal/platform"
)

func (System) Caches() []platform.Cache {
	return []platform.Cache{
		{
			Group:       platform.SystemCaches,
			Name:        "Windows web cache",
			Description: "Internet files that Windows and older programs keep",
			Folders:     []string{local(`Microsoft\Windows\INetCache`)},
		},
		{
			Group:       platform.SystemCaches,
			Name:        "Graphics shader caches",
			Description: "Games may load slower the first time after clearing",
			Folders: []string{
				local(`D3DSCache`),
				local(`NVIDIA\DXCache`),
				local(`NVIDIA\GLCache`),
				local(`AMD\DxCache`),
			},
		},
		{
			Group:       platform.SystemCaches,
			Name:        "Crash reports",
			Description: "Memory dumps and error reports of programs that crashed",
			Folders: []string{
				local(`CrashDumps`),
				local(`Microsoft\Windows\WER\ReportArchive`),
				local(`Microsoft\Windows\WER\ReportQueue`),
			},
		},
		{
			Group:       platform.SystemCaches,
			Name:        "Windows temporary files",
			Description: "Left behind by Windows itself and its services",
			NeedsAdmin:  true,
			Folders:     []string{inFolderOf("SystemRoot", `Temp`)},
		},
		{
			Group:       platform.SystemCaches,
			Name:        "Windows Update downloads",
			Description: "Installers of updates. Windows downloads again what it still needs",
			NeedsAdmin:  true,
			Folders:     []string{inFolderOf("SystemRoot", `SoftwareDistribution\Download`)},
		},
		{
			Group:       platform.SystemCaches,
			Name:        "Windows error reports",
			Description: "Reports about Windows itself and its services",
			NeedsAdmin:  true,
			Folders: []string{
				inFolderOf("ProgramData", `Microsoft\Windows\WER\ReportArchive`),
				inFolderOf("ProgramData", `Microsoft\Windows\WER\ReportQueue`),
			},
		},
		{
			Group:       platform.ApplicationCaches,
			Name:        "Desktop apps",
			Description: "Discord, Slack, VS Code and others built on web pages. Close them first to clear more",
			Folders: []string{
				roaming(`Code\CachedData`),
				roaming(`Code\CachedExtensionVSIXs`),
			},
			ChromiumProfiles: []string{
				roaming(`*`), // an app made with Electron is a profile itself
				roaming(`*\Partitions\*`),
				local(`*\EBWebView\*`), // apps with WebView2, a part of Windows
			},
		},
		{
			Group:       platform.ApplicationCaches,
			Name:        "Microsoft Store apps",
			Description: "Temporary files of apps from the Store",
			Folders: []string{
				local(`Packages\*\AC\INetCache`),
				local(`Packages\*\AC\Temp`),
				local(`Packages\*\TempState`),
			},
		},
		{
			Group:       platform.ApplicationCaches,
			Name:        "Developer caches",
			Description: "npm, Yarn, pip, NuGet and Go. Downloaded or built again when needed",
			Folders: []string{
				local(`npm-cache\_cacache`),
				local(`Yarn\Cache`),
				local(`pip\Cache`),
				local(`NuGet\v3-cache`),
				local(`go-build`),
			},
		},
	}
}

func local(path string) string {
	return inFolderOf("LOCALAPPDATA", path)
}

func roaming(path string) string {
	return inFolderOf("APPDATA", path)
}

// inFolderOf returns a path in the folder that an environment variable names. It
// is relative if the variable is not set, and the cleaner skips such paths.
func inFolderOf(variable, path string) string {
	return filepath.Join(os.Getenv(variable), path)
}

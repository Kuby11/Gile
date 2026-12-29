//go:build windows

package windows

import (
	"golang.org/x/sys/windows"

	"gile/internal/platform"
)

var shell32 = windows.NewLazySystemDLL("shell32.dll")

// System does not embed the portable one, so that the compiler reports what is
// missing when platform.System grows.
type System struct{}

func (System) Info() platform.Info {
	return platform.Info{
		Name:        "Windows",
		FileManager: "Explorer",
		Trash:       "Recycle Bin",

		CanCut:            true,
		CanShowProperties: true,
		CanStartAsAdmin:   true,
		CanSchedule:       true,
	}
}

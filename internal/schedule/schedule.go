package schedule

import (
	"errors"
	"os"
	"strings"

	"gile/internal/config"
	"gile/internal/platform"
	"gile/internal/platform/current"
)

// CleanFlag starts the app without a window, to clean and quit.
const CleanFlag = "--clean"

// Apply sets the schedule to the settings, or removes it when the automatic
// cleaner is off.
func Apply(settings config.AutoClean) error {
	system := current.System()

	if !settings.Enabled {
		return system.Unschedule()
	}

	program, err := os.Executable()
	if err != nil {
		return err
	}

	// "go run" builds the app in a temporary folder that is soon gone.
	if strings.HasPrefix(strings.ToLower(program), strings.ToLower(os.TempDir())) {
		return errors.New("build the app first: a schedule cannot start an app run with \"go run\"")
	}

	weekday := settings.Every
	if weekday == config.Daily {
		weekday = ""
	}

	return system.Schedule(platform.Task{
		Program:  program,
		Argument: CleanFlag,
		Weekday:  weekday,
		Time:     settings.Time,
	})
}

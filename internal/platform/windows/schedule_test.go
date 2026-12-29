//go:build windows

package windows

import (
	"testing"

	"gile/internal/platform"
)

// The script runs in PowerShell only up to the last step, which would add the
// task to the Task Scheduler: the test describes a task, and leaves none.
func TestTaskScript(t *testing.T) {
	exe := `D:\it's mine\Gile.exe`

	for name, test := range map[string]struct{ weekday, check string }{
		"daily":  {"", `$trigger.DaysInterval -eq 1`},
		"weekly": {"Sunday", `$trigger.DaysOfWeek -eq 1`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			script := taskScript(platform.Task{Program: exe, Argument: "--clean", Weekday: test.weekday, Time: "18:30"})

			err := runPowerShell(script + `
if (-not (` + test.check + `)) { throw "wrong days" }
if (([datetime]$trigger.StartBoundary).ToString('HH:mm') -ne '18:30') { throw "starts at $($trigger.StartBoundary)" }
if ($action.Execute -ne ` + quote(exe) + ` -or $action.Arguments -ne '--clean') { throw "runs $($action.Execute) $($action.Arguments)" }
if (-not $settings.StartWhenAvailable) { throw "skips missed runs" }
`)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

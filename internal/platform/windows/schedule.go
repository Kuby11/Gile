//go:build windows

package windows

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"

	"gile/internal/platform"
)

const taskName = "Gile AutoClean"

// Schedule adds the task to the Windows Task Scheduler.
func (System) Schedule(task platform.Task) error {
	register := fmt.Sprintf(
		"Register-ScheduledTask -TaskName %s -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null\n",
		quote(taskName))

	return runPowerShell(taskScript(task) + register)
}

func (System) Unschedule() error {
	remove := fmt.Sprintf(
		"Get-ScheduledTask | Where-Object TaskName -eq %s | Unregister-ScheduledTask -Confirm:$false\n",
		quote(taskName))

	return runPowerShell(remove)
}

func taskScript(task platform.Task) string {
	when := "-Daily"
	if task.Weekday != "" {
		when = "-Weekly -DaysOfWeek " + quote(task.Weekday)
	}

	return fmt.Sprintf(`
$action = New-ScheduledTaskAction -Execute %s -Argument %s
$trigger = New-ScheduledTaskTrigger %s -At %s
# Run as soon as possible after a missed start, and on battery too.
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
`, quote(task.Program), quote(task.Argument), when, quote(task.Time))
}

// quote writes s as a PowerShell string, in which nothing is expanded.
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func runPowerShell(script string) error {
	script = "$ErrorActionPreference = 'Stop'\n" + script
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}

	return nil
}

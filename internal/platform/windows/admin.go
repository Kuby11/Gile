//go:build windows

package windows

import (
	"os"

	"golang.org/x/sys/windows"
)

func (System) IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func (System) StartAsAdmin() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}

	executable, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	runAsAdmin := windows.StringToUTF16Ptr("runas")

	return windows.ShellExecute(0, runAsAdmin, executable, nil, nil, windows.SW_SHOWNORMAL)
}

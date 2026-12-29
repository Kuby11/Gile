//go:build windows

package windows

import (
	"errors"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"golang.org/x/sys/windows"
)

var shObjectProperties = shell32.NewProc("SHObjectProperties")

func (System) CutFile(path string) error {
	data, err := cutData(path)
	if err != nil {
		return err
	}

	return mygo.Clipboard.Write(data)
}

// cutData returns what Explorer puts on the clipboard for a cut file: the file,
// and that pasting should move rather than copy it.
func cutData(path string) (transfer.Data, error) {
	files, err := transfer.FileData(path)
	if err != nil {
		return transfer.Data{}, err
	}

	// DROPEFFECT_MOVE, as a 32-bit number.
	move := transfer.Bytes("Preferred DropEffect", []byte{2, 0, 0, 0})
	items := append(files.Items(), transfer.NewItem(move))

	return transfer.New(items...), nil
}

func (System) ShowProperties(path string) error {
	const isFilePath = 2

	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	shown, _, _ := shObjectProperties.Call(0, isFilePath, uintptr(unsafe.Pointer(name)), 0)
	if shown == 0 {
		return errors.New("Windows could not show the properties")
	}

	return nil
}

//go:build windows

package windows

import (
	"fmt"
	"unsafe"

	"gile/internal/platform"
)

var (
	queryRecycleBin = shell32.NewProc("SHQueryRecycleBinW")
	emptyRecycleBin = shell32.NewProc("SHEmptyRecycleBinW")
)

// TrashContents counts what is in the Recycle Bin of all drives.
func (System) TrashContents() (platform.Contents, error) {
	// SHQUERYRBINFO of the Windows API.
	var info struct {
		structSize uint32
		_          uint32
		bytes      int64
		items      int64
	}

	info.structSize = uint32(unsafe.Sizeof(info))

	code, _, _ := queryRecycleBin.Call(0, uintptr(unsafe.Pointer(&info)))
	if code != 0 {
		return platform.Contents{}, fmt.Errorf("the Recycle Bin could not be read (error %#x)", uint32(code))
	}

	return platform.Contents{Items: int(info.items), Bytes: info.bytes}, nil
}

func (System) EmptyTrash() error {
	const (
		withoutAsking   = 1
		withoutProgress = 2
		withoutSound    = 4
	)

	code, _, _ := emptyRecycleBin.Call(0, 0, withoutAsking|withoutProgress|withoutSound)
	if code != 0 {
		return fmt.Errorf("the Recycle Bin could not be emptied (error %#x)", uint32(code))
	}

	return nil
}

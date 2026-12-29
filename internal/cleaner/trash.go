package cleaner

import "gile/internal/platform"

type trash struct {
	system platform.Cleanup
}

func (t trash) Size() int64 {
	contents, _ := t.system.TrashContents()

	return contents.Bytes
}

func (t trash) Clean() Result {
	before, err := t.system.TrashContents()
	if err != nil || before.Items == 0 {
		return Result{}
	}

	// Some files can fail while others are deleted, so look at what is left
	// rather than at the error.
	_ = t.system.EmptyTrash()

	after, err := t.system.TrashContents()
	if err != nil {
		return Result{Failed: before.Items}
	}

	return Result{
		Files:  before.Items - after.Items,
		Bytes:  before.Bytes - after.Bytes,
		Failed: after.Items,
	}
}

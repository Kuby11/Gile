package view

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"gile/internal/disk"
)

type unusedTab struct {
	files  []disk.Node
	ticked map[disk.Node]bool
	list   ui.ListState
}

func (u *unusedTab) tick(file disk.Node, on bool) {
	if on {
		u.ticked[file] = true
	} else {
		delete(u.ticked, file)
	}
}

func (u *unusedTab) tickedFiles() []disk.Node {
	var ticked []disk.Node

	for _, file := range u.files {
		if u.ticked[file] {
			ticked = append(ticked, file)
		}
	}

	return ticked
}

func (a *App) viewUnused(c *ui.Context) {
	a.viewUnusedFilter(c)

	if a.disk.tree == nil {
		message(c, "Scan a drive or a folder in the Disk tab first.")

		return
	}

	if len(a.unused.files) == 0 {
		message(c, "No unused files here.")

		return
	}

	const hint = "Check each file before you tick it: a game or program outside Program Files may still need its old files."

	ui.Text(c, hint).TextColor(c.Theme().TextMuted)
	a.viewUnusedFiles(c)
	a.viewUnusedBar(c)
}

func (a *App) viewUnusedFilter(c *ui.Context) {
	filter := &a.cfg.Unused

	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, "Not used for")
		daysChanged := numberInput(c, &filter.Days, 1, 3650, "Days")

		ui.Text(c, "days, and at least")
		sizeChanged := numberInput(c, &filter.MinSizeMB, 0, 100_000, "Size in MB")

		ui.Text(c, "MB large")

		if daysChanged || sizeChanged {
			a.saveConfig()
			a.findUnused()
		}
	})
}

func (a *App) viewUnusedFiles(c *ui.Context) {
	u := &a.unused
	u.list.Key = func(row int) any { return u.files[row] }
	u.list.RowHeight = 30
	u.list.CellMenu = func(m *ui.Menu, row, _ int) { a.buildMenu(m, u.files[row]) }

	columns := []ui.TableColumn{
		{Title: "", ID: "tick", Width: 44, Fixed: true},
		{Title: "Name", MinWidth: 160},
		{Title: "Folder", MinWidth: 160},
		{Title: "Size", Width: 90, Align: ui.End},
		{Title: "Last used", Width: 100, Align: ui.End},
	}

	cell := func(row, column int) {
		file := u.files[row]

		switch column {
		case 0:
			ticked := u.ticked[file]
			box := ui.Checkbox(c, &ticked, "").Label("Select " + file.Name()).Disabled(a.busy != "")

			if box.Changed() {
				u.tick(file, ticked)
			}

		case 1:
			name := ui.Text(c, file.Name()).SingleLine().FillWidth()
			if name.RowClicked() {
				a.openMenu(c, file)
			}

		case 2:
			folder := filepath.Dir(file.Path())
			ui.Text(c, folder).TextColor(c.Theme().TextMuted).SingleLine()

		case 3:
			ui.Text(c, disk.FormatSize(file.Size())).SingleLine()

		case 4:
			ui.Text(c, formatDate(file.LastUsed())).SingleLine()
		}
	}

	ui.Table(c, &u.list, columns, len(u.files), cell).Label("Unused files").Grow(1)
}

func (a *App) viewUnusedBar(c *ui.Context) {
	u := &a.unused
	ticked := u.tickedFiles()

	status := fmt.Sprintf("%s, %s", plural(len(u.files), "unused file"), disk.FormatSize(totalSize(u.files)))
	if a.busy != "" {
		status = a.busy
	}

	deleteLabel := "Delete…"
	if len(ticked) > 0 {
		deleteLabel = fmt.Sprintf("Delete %s…", disk.FormatSize(totalSize(ticked)))
	}

	ui.Row(c).Gap(8).Children(func() {
		all := len(ticked) == len(u.files)

		if ui.Checkbox(c, &all, "Select all").Disabled(a.busy != "").Changed() {
			for _, file := range u.files {
				u.tick(file, all)
			}
		}

		ui.Text(c, status).TextColor(c.Theme().TextMuted).SingleLine().Grow(1)

		isBlocked := len(ticked) == 0 || a.busy != ""
		if ui.PrimaryButton(c.Key("delete"), deleteLabel).Disabled(isBlocked).Clicked() {
			a.askDelete(false, ticked...)
		}
	})
}

func totalSize(files []disk.Node) int64 {
	var size int64

	for _, file := range files {
		size += file.Size()
	}

	return size
}

package view

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"gile/internal/disk"
)

const (
	columnName = iota
	columnShare
	columnSize
	columnFiles
	columnLastUsed
)

func (a *App) viewTree(c *ui.Context) {
	d := &a.disk
	d.outline.List.Selected = &d.selected
	d.outline.List.RowHeight = 28
	d.outline.List.KeepAccent = true
	d.outline.List.CellMenu = func(m *ui.Menu, row, _ int) { a.buildMenu(m, d.outline.Item(row)) }

	columns := []ui.TableColumn{
		columnName:     {Title: "Name", MinWidth: 200},
		columnShare:    {Title: "Of parent folder", Width: 150},
		columnSize:     {Title: "Size", Width: 90, Align: ui.End},
		columnFiles:    {Title: "Files", Width: 90, Align: ui.End},
		columnLastUsed: {Title: "Last used", Width: 100, Align: ui.End},
	}

	roots := []disk.Node{d.tree.Root()}
	children := func(node disk.Node) []disk.Node { return node.Children() }

	cell := func(node disk.Node, column int) {
		content := ui.Row(c).Gap(6).FillWidth().Height(28)
		if columns[column].Align == ui.End {
			content.Justify(ui.End)
		}

		content.Children(func() { viewTreeCell(c, node, column) })

		if content.RowClicked() {
			a.openMenu(c, node)
		}
	}

	ui.OutlineTable(c, &d.outline, columns, roots, children, cell).Label("Files and folders").Fill()
	d.revealInTree(c)
}

func viewTreeCell(c *ui.Context, node disk.Node, column int) {
	switch column {
	case columnName:
		viewName(c, node)

	case columnShare:
		percent := fmt.Sprintf("%.0f%%", 100*node.Share())

		ui.Progress(c, node.Share()).Label("Share").Grow(1)
		ui.Text(c, percent).Width(36).TextAlign(ui.End).SingleLine()

	case columnSize:
		ui.Text(c, disk.FormatSize(node.Size())).SingleLine()

	case columnFiles:
		if node.IsDir() {
			ui.Text(c, thousands(int64(node.Files()))).SingleLine()
		}

	case columnLastUsed:
		ui.Text(c, formatDate(node.LastUsed())).SingleLine()
	}
}

func viewName(c *ui.Context, node disk.Node) {
	icon := fileIcon
	if node.IsDir() {
		icon = folderIcon
	}

	ui.Icon(c, icon).Shrink(0)
	ui.Text(c, node.Name()).SingleLine().Shrink(1)

	if node.IsUnused() {
		ui.Badge(c, "Unused").Shrink(0)
	}
}

// revealInTree selects the file or folder that was clicked in the map. Its
// folders are open since the click, so by now it has a row.
func (d *diskTab) revealInTree(c *ui.Context) {
	if d.reveal.IsNone() {
		return
	}

	for row := range d.outline.Rows() {
		if d.outline.Item(row) == d.reveal {
			d.outline.List.Choose(row)
			d.outline.List.ScrollTo(row, ui.Center)
			c.Invalidate()

			break
		}
	}

	d.reveal = disk.Node{}
}

func (d *diskTab) openTo(node disk.Node) {
	for folder := node; !folder.IsRoot(); {
		folder = folder.Parent()
		d.outline.Open.Add(folder)
	}

	d.reveal = node
}

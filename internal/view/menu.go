package view

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"gile/internal/disk"
	"gile/internal/platform/current"
)

type fileMenu struct {
	node disk.Node // none before the first click
	open bool
	x, y float32 // in the window
}

func (a *App) openMenu(c *ui.Context, node disk.Node) {
	x, y, _ := c.Root().PointerPosition()
	a.menu = fileMenu{node: node, open: true, x: x, y: y}
}

// viewMenu puts the menu on an invisible button where the user clicked.
func (a *App) viewMenu(c *ui.Context) {
	menu := &a.menu
	if menu.node.IsNone() {
		return
	}

	button := ui.Box(c.Key("file menu")).Label("Actions").Absolute().Left(menu.x).Top(menu.y).Size(1, 1)
	button.IgnoreInput(true) // a second click there is for what is below it

	button.PopoverMenuButton(func(m *ui.Menu) {
		a.buildMenu(m, menu.node)
	}, ui.PopoverMenuButtonOptions{Open: &menu.open})
}

func (a *App) buildMenu(m *ui.Menu, node disk.Node) {
	path := node.Path()
	isLocked := !a.canDelete(node)

	if m.Item("Open").Chosen() {
		a.report(mygo.Shell.OpenPath(path))
	}

	if m.Item("Show in " + system.FileManager).Chosen() {
		mygo.Shell.ShowItemInFolder(path)
	}

	if node.IsDir() && m.Item("Scan only this folder").Disabled(a.busy != "").Chosen() {
		a.tab = 0
		a.disk.target = path
		a.scan()
	}

	m.Separator()

	if system.CanCut && m.Item("Cut").Disabled(isLocked).Chosen() {
		a.report(current.System().CutFile(path))
	}

	if m.Item("Copy").Chosen() {
		a.report(mygo.Clipboard.WriteFiles(path))
	}

	if m.Item("Copy path").Chosen() {
		mygo.Clipboard.WriteText(path)
	}

	m.Separator()

	if m.Item("Delete…").Disabled(isLocked).Chosen() {
		a.askDelete(false, node)
	}

	if m.Item("Delete for good…").Danger().Disabled(isLocked).Chosen() {
		a.askDelete(true, node)
	}

	if !system.CanShowProperties {
		return
	}

	m.Separator()

	if m.Item("Properties").Chosen() {
		a.report(current.System().ShowProperties(path))
	}
}

func (a *App) canDelete(node disk.Node) bool {
	isNeeded := disk.CheckDelete(node.Path()) != nil

	return !node.IsRoot() && !isNeeded && a.busy == ""
}

func (a *App) report(err error) {
	if err != nil {
		a.toast = err.Error()
	}
}

// Package view is the app's window: a tab for each thing it does.
package view

import (
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"gile/internal/cleaner"
	"gile/internal/config"
	"gile/internal/platform/current"
)

// system has the words of the system the app runs on, and what it can do.
var system = current.System().Info()

// App is the state the window shows. Only the UI thread touches it: slow work
// goes through inBackground.
type App struct {
	window *mygo.Window
	cfg    config.Config

	tab   int
	toast string // a message to show in the next frame
	busy  string // what the app is doing, "" when it is free

	disk     diskTab
	unused   unusedTab
	caches   cacheTab
	auto     autoTab
	menu     fileMenu
	deletion deletion

	// inBackground runs work away from the UI thread, then the function it
	// returns on the UI thread, to show the result. Tests replace it.
	inBackground func(work func() (show func()))

	// trash moves a file or folder to the trash, and erase deletes it for
	// good. Tests replace them.
	trash func(path string) error
	erase func(path string) error
}

func New(cfg config.Config) *App {
	a := &App{
		cfg:   cfg,
		trash: mygo.Shell.TrashItem,
		erase: os.RemoveAll,
	}

	a.inBackground = func(work func() func()) {
		go func() { a.window.Update(work()) }()
	}

	a.disk = newDiskTab(current.System().Drives())
	a.caches.isAdmin = current.System().IsAdmin()
	a.auto.lastRun = cleaner.LastRun()

	return a
}

func (a *App) Open(problem error) {
	if problem != nil {
		a.toast = "Your settings could not be read: " + problem.Error()
	}

	a.window = mygo.NewWindow(mygo.WindowOptions{
		Title:     "Gile",
		Width:     1100,
		Height:    760,
		MinWidth:  760,
		MinHeight: 520,
		StateKey:  "main", // opens where the user left it
		Content:   ui.View(a.View),
	})
}

func (a *App) View(c *ui.Context) {
	c.SetMenuPresentation(ui.PopoverMenus)

	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}

	ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
		ui.Tabs(c, &a.tab, "Disk", "Unused files", "Clean up", "Auto clean")

		switch a.tab {
		case 0:
			a.viewDisk(c)
		case 1:
			a.viewUnused(c)
		case 2:
			a.viewCaches(c)
		case 3:
			a.viewAuto(c)
		}
	})

	a.viewMenu(c)
	a.viewDeletion(c)
}

func (a *App) saveConfig() bool {
	if err := config.Save(a.cfg); err != nil {
		a.toast = "Settings could not be saved: " + err.Error()

		return false
	}

	return true
}

// chooseFolder asks for a folder with the system's dialog, and hands it to use
// unless the user cancels.
func (a *App) chooseFolder(use func(folder string)) {
	options := mygo.OpenDialogOptions{
		Parent:    a.window,
		Title:     "Choose a folder",
		Directory: true,
	}

	a.inBackground(func() func() {
		paths, err := mygo.Dialog.Open(options)

		return func() {
			if err != nil {
				a.toast = err.Error()

				return
			}

			if len(paths) > 0 {
				use(paths[0])
			}
		}
	})
}

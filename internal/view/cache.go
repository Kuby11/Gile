package view

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"gile/internal/cleaner"
	"gile/internal/disk"
	"gile/internal/platform/current"
)

type cacheTab struct {
	rows      []cacheRow
	measuring bool
	asking    bool
	isAdmin   bool
}

type cacheRow struct {
	cache  cleaner.Cache
	size   int64
	ticked bool
}

func (t *cacheTab) tickedCaches() (caches []cleaner.Cache, size int64) {
	for _, row := range t.rows {
		if row.ticked {
			caches = append(caches, row.cache)
			size += row.size
		}
	}

	return caches, size
}

func (a *App) measureCaches() {
	a.caches.measuring = true

	a.inBackground(func() func() {
		var rows []cacheRow

		for _, cache := range cleaner.Caches() {
			rows = append(rows, cacheRow{cache: cache, size: cache.Size()})
		}

		return func() {
			a.caches.rows = rows
			a.caches.measuring = false
		}
	})
}

func (a *App) viewCaches(c *ui.Context) {
	t := &a.caches

	if t.rows == nil && !t.measuring {
		a.measureCaches()
	}

	if t.measuring {
		ui.Column(c).Grow(1).Center().Gap(12).Children(func() {
			ui.Progress(c, -1).Label("Measuring").Width(280)
			ui.Text(c, "Measuring…")
		})

		return
	}

	const hint = "Programs make cache files again when they need them. Those used in the last 24 hours are kept and not counted."

	ui.Text(c, hint).TextColor(c.Theme().TextMuted)
	a.viewCacheList(c)
	a.viewCacheBar(c)
}

func (a *App) viewCacheList(c *ui.Context) {
	ui.Scroll(c).Grow(1).Children(func() {
		group := ""

		for rows := a.caches.rows; len(rows) > 0; {
			cache := rows[0].cache

			if cache.Group != group {
				group = cache.Group
				viewCacheGroup(c, group)
			}

			if cache.Browser == "" {
				a.viewCacheRow(c.Key(cache.Name), &rows[0])
				rows = rows[1:]

				continue
			}

			options := optionsOf(cache.Browser, rows)
			a.viewBrowserRow(c.Key(cache.Browser), options)
			rows = rows[len(options):]
		}
	})
}

// optionsOf returns the first rows, as long as they are of the same browser.
func optionsOf(browser string, rows []cacheRow) []cacheRow {
	isOther := func(row cacheRow) bool { return row.cache.Browser != browser }

	if end := slices.IndexFunc(rows, isOther); end >= 0 {
		return rows[:end]
	}

	return rows
}

func viewCacheGroup(c *ui.Context, group string) {
	ui.Text(c, group).Bold().Padding(12, 0, 4, 0)

	if group == cleaner.GroupBrowsers {
		const hint = "Close a browser before you clean it. Cookies and history go whole, recent ones too. Without cookies, websites sign you out."

		ui.Text(c, hint).TextColor(c.Theme().TextMuted)
	}
}

func (a *App) viewBrowserRow(c *ui.Context, options []cacheRow) {
	cacheLine(c).Children(func() {
		ui.Text(c, options[0].cache.Browser).Width(170).SingleLine()

		for i := range options {
			option := &options[i]
			isBlocked := option.size == 0 || a.busy != ""
			label := fmt.Sprintf("%s, %s", option.cache.Option, disk.FormatSize(option.size))

			box := ui.Checkbox(c.Key(option.cache.Name), &option.ticked, label)
			box.Label(option.cache.Name).Disabled(isBlocked).Width(210)
		}
	})
}

func (a *App) viewCacheRow(c *ui.Context, row *cacheRow) {
	theme := c.Theme()
	isLocked := row.cache.NeedsAdmin && !a.caches.isAdmin
	isBlocked := isLocked || row.size == 0 || a.busy != ""

	description := row.cache.Description
	if isLocked {
		description += ". Needs administrator rights"
	}

	cacheLine(c).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Checkbox(c, &row.ticked, row.cache.Name).Disabled(isBlocked)
			ui.Text(c, description).TextColor(theme.TextMuted).PaddingLeft(24)
		})

		ui.Text(c, disk.FormatSize(row.size))
	})
}

func cacheLine(c *ui.Context) ui.Element {
	return ui.Row(c).Gap(12).Padding(8, 4).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border)
}

func (a *App) viewCacheBar(c *ui.Context) {
	t := &a.caches
	ticked, size := t.tickedCaches()

	label := "Clean…"
	if len(ticked) > 0 {
		label = fmt.Sprintf("Clean %s…", disk.FormatSize(size))
	}

	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, a.busy).TextColor(c.Theme().TextMuted).Grow(1)

		canRestart := system.CanStartAsAdmin && !t.isAdmin
		if canRestart && ui.Button(c, "Restart as administrator").Disabled(a.busy != "").Clicked() {
			a.restartAsAdmin()
		}

		if ui.Button(c, "Measure again").Disabled(a.busy != "").Clicked() {
			a.measureCaches()
		}

		isBlocked := len(ticked) == 0 || a.busy != ""
		if ui.PrimaryButton(c.Key("clean"), label).Disabled(isBlocked).Clicked() {
			t.asking = true
		}
	})

	question := fmt.Sprintf("Clean %s?", disk.FormatSize(size))
	detail := "This deletes the files for good. You cannot restore them."

	if confirm(c, &t.asking, question, detail, "Clean") {
		a.cleanCaches(ticked)
	}
}

func (a *App) cleanCaches(caches []cleaner.Cache) {
	a.busy = "Cleaning…"

	a.inBackground(func() func() {
		var (
			freed  int64
			failed int
		)

		for _, cache := range caches {
			result := cache.Clean()
			freed += result.Bytes
			failed += result.Failed
		}

		drives := current.System().Drives()

		return func() {
			a.busy = ""
			a.disk.drives = drives
			a.toast = "Freed " + disk.FormatSize(freed)

			if failed > 0 {
				a.toast += ". " + plural(failed, "file") + " in use or protected"
			}

			a.measureCaches()
		}
	})
}

func (a *App) restartAsAdmin() {
	if err := current.System().StartAsAdmin(); err != nil {
		a.toast = "Not restarted: " + err.Error()

		return
	}

	mygo.App.Quit()
}

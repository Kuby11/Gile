package view

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"gile/internal/cleaner"
	"gile/internal/config"
	"gile/internal/schedule"
)

// autoTab edits the automatic cleaner. Changes apply once saved.
type autoTab struct {
	caches  []cleaner.Cache // those it can clear, nil until the tab shows
	lastRun string          // the last line of the log, "" before the first run
	asking  bool
}

var everyOptions = []string{
	config.Daily,
	"Monday",
	"Tuesday",
	"Wednesday",
	"Thursday",
	"Friday",
	"Saturday",
	"Sunday",
}

func (a *App) viewAuto(c *ui.Context) {
	if a.auto.caches == nil {
		a.auto.caches = cachesWithoutAdmin()
	}

	ui.Scroll(c).Grow(1).Gap(20).Children(func() {
		if system.CanSchedule {
			section(c, "Schedule", system.Name+" runs the cleaner at this time, also when this app is closed.", func() {
				a.viewSchedule(c)
			})
		}

		section(c, "Clean these", "Deleted for good. Clearing cookies signs you out of websites.", func() {
			a.viewAutoCaches(c)
		})

		section(c, "Clean these folders", "Files not used for the given days go to the "+system.Trash+", from subfolders too.", func() {
			a.viewRules(c)
		})
	})

	a.viewAutoBar(c)
}

// cachesWithoutAdmin returns the caches that a scheduled run can clear, which
// has the rights of the user.
func cachesWithoutAdmin() []cleaner.Cache {
	return slices.DeleteFunc(cleaner.Caches(), func(cache cleaner.Cache) bool {
		return cache.NeedsAdmin
	})
}

func (a *App) viewSchedule(c *ui.Context) {
	const clock = "15:04"

	settings := &a.cfg.AutoClean

	ui.Row(c).Gap(12).Children(func() {
		ui.Switch(c, &settings.Enabled).Label("Clean automatically")
		ui.Text(c, "Clean automatically")
		ui.Select(c, &settings.Every, everyOptions).Label("Day").Width(140)
		ui.Text(c, "at")

		at, err := time.Parse(clock, settings.Time)
		if err != nil {
			at = time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)
		}

		if ui.TimeInput(c, &at).Label("Time").Changed() {
			settings.Time = at.Format(clock)
		}
	})
}

func (a *App) viewAutoCaches(c *ui.Context) {
	var groups []string

	for _, cache := range a.auto.caches {
		if !slices.Contains(groups, cache.Group) {
			groups = append(groups, cache.Group)
		}
	}

	ui.Row(c).Gap(24).AlignItems(ui.Start).Children(func() {
		for _, group := range groups {
			ui.Column(c.Key(group)).Gap(6).Grow(1).Children(func() {
				ui.Text(c, group).TextColor(c.Theme().TextMuted)
				a.viewAutoGroup(c, group)
			})
		}
	})
}

func (a *App) viewAutoGroup(c *ui.Context, group string) {
	settings := &a.cfg.AutoClean

	for _, cache := range a.auto.caches {
		if cache.Group != group {
			continue
		}

		label := cache.Name

		switch {
		case cache.Browser != "":
			label = cache.Browser + " " + strings.ToLower(cache.Option)
		case cache.Name == group:
			label = "Empty it" // the only one of its group
		}

		ticked := slices.Contains(settings.Caches, cache.Name)
		if ui.Checkbox(c.Key(cache.Name), &ticked, label).Changed() {
			settings.Caches = toggle(settings.Caches, cache.Name)
		}
	}
}

func (a *App) viewRules(c *ui.Context) {
	settings := &a.cfg.AutoClean

	for i := range settings.Rules {
		a.viewRule(c.Key(i), i)
	}

	ui.Row(c).Children(func() {
		if ui.Button(c, "Add folder…").Clicked() {
			a.chooseFolder(func(folder string) {
				settings.Rules = append(settings.Rules, config.Rule{Folder: folder, Days: 30})
			})
		}
	})
}

func (a *App) viewRule(c *ui.Context, index int) {
	settings := &a.cfg.AutoClean
	rule := &settings.Rules[index]

	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, rule.Folder).SingleLine().Grow(1).Shrink(1)

		if err := cleaner.CheckRule(*rule); err != nil {
			ui.Text(c, "Not allowed: "+err.Error()).TextColor(c.Theme().Danger).SingleLine()
		}

		ui.Text(c, "Not used for")
		numberInput(c, &rule.Days, 1, 3650, "Days for "+rule.Folder)
		ui.Text(c, "days")

		// OnClick waits until all rules are built, which the removal would disturb.
		ui.Button(c, "Remove").OnClick(func() {
			settings.Rules = slices.Delete(settings.Rules, index, index+1)
		})
	})
}

func (a *App) viewAutoBar(c *ui.Context) {
	isWrong := func(rule config.Rule) bool { return cleaner.CheckRule(rule) != nil }
	isBlocked := a.busy != "" || slices.ContainsFunc(a.cfg.AutoClean.Rules, isWrong)

	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, a.autoStatus()).TextColor(c.Theme().TextMuted).SingleLine().Grow(1).Shrink(1)

		if ui.Button(c, "Run now…").Disabled(isBlocked).Clicked() {
			a.auto.asking = true
		}

		if ui.PrimaryButton(c, "Save").Disabled(isBlocked).Clicked() {
			a.saveAutoClean()
		}
	})

	detail := "This deletes what is ticked for good, and moves old files of the folders above to the " + system.Trash + "."

	if confirm(c, &a.auto.asking, "Clean now?", detail, "Clean") {
		a.runAutoClean()
	}
}

func (a *App) autoStatus() string {
	if a.busy != "" {
		return a.busy
	}

	if a.auto.lastRun == "" {
		return "Never run yet"
	}

	return "Last run: " + a.auto.lastRun
}

func (a *App) saveAutoClean() {
	if !a.saveConfig() {
		return
	}

	if !system.CanSchedule {
		a.toast = "Saved"

		return
	}

	settings := a.cfg.AutoClean
	a.busy = "Saving…"

	a.inBackground(func() func() {
		err := schedule.Apply(settings)

		return func() {
			a.busy = ""

			switch {
			case err != nil:
				a.toast = "The schedule could not be set: " + err.Error()
			case settings.Enabled:
				a.toast = "Saved. The cleaner runs by itself from now on."
			default:
				a.toast = "Saved. The automatic cleaner is off."
			}
		}
	})
}

func (a *App) runAutoClean() {
	settings := a.cfg.AutoClean
	settings.Rules = slices.Clone(settings.Rules) // the user can edit them meanwhile
	a.busy = "Cleaning…"

	a.inBackground(func() func() {
		report := cleaner.Run(settings, a.trash)
		err := cleaner.WriteLog(report)

		return func() {
			a.busy = ""
			a.auto.lastRun = cleaner.LastRun()
			a.toast = report.String()

			if err != nil {
				a.toast += ". The log could not be written: " + err.Error()
			}
		}
	})
}

func section(c *ui.Context, title, description string, content func()) {
	ui.Column(c.Key(title)).Gap(8).Children(func() {
		ui.Text(c, title).Bold()
		ui.Text(c, description).TextColor(c.Theme().TextMuted)
		content()
	})
}

func toggle(names []string, name string) []string {
	names = slices.Clone(names)

	index := slices.Index(names, name)
	if index < 0 {
		return append(names, name)
	}

	return slices.Delete(names, index, index+1)
}

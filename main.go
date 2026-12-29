// Gile shows what takes the space of a disk, and helps to free it.
//
// Started with --clean, as the system does on the user's schedule, it
// cleans without a window and quits.
package main

import (
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"slices"

	"github.com/egoist/mygo"

	"gile/internal/cleaner"
	"gile/internal/config"
	"gile/internal/schedule"
	"gile/internal/view"
)

func main() {
	// Collect garbage once it reaches 30% of the memory in use, rather than 100%:
	// the tree of a full drive is large, and the app should not take it twice.
	debug.SetGCPercent(30)

	cfg, err := config.Load()

	start := func() { view.New(cfg).Open(err) }

	if slices.Contains(os.Args[1:], schedule.CleanFlag) {
		start = func() { go cleanAndQuit(cfg, err) }
	}

	mygo.App.WhenReady(start)

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// cleanAndQuit runs the automatic cleaner. problem is what went wrong reading
// the settings, if anything did.
func cleanAndQuit(cfg config.Config, problem error) {
	defer mygo.App.Quit()

	var report cleaner.Report

	if problem != nil {
		// Never clean by other settings than the user's.
		report.Problems = []string{fmt.Sprintf("the settings could not be read: %v", problem)}
	} else {
		report = cleaner.Run(cfg.AutoClean, mygo.Shell.TrashItem)
	}

	if err := cleaner.WriteLog(report); err != nil {
		log.Println(err)
	}
}

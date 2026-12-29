package view

import (
	"context"
	"runtime/debug"
	"time"

	"gile/internal/cleaner"
	"gile/internal/disk"
)

func (a *App) scan() {
	ctx, cancel := context.WithCancel(context.Background())
	target := a.disk.target
	progress := new(disk.Progress)

	// Let go of the tree shown before, for its memory to be free for the new one.
	a.disk.clear()
	a.menu = fileMenu{}
	a.deletion = deletion{}
	a.findUnused()

	a.disk.cancel = cancel
	a.disk.progress = progress

	a.inBackground(func() func() {
		started := time.Now()
		tree, err := disk.Scan(ctx, target, progress)
		took := time.Since(started)

		return func() {
			wasStopped := ctx.Err() != nil

			cancel()

			a.disk.cancel = nil

			if wasStopped {
				return
			}

			if err != nil {
				a.toast = "Could not scan: " + err.Error()

				return
			}

			a.disk.show(tree, took)
			a.findUnused()

			// Reading leaves behind more garbage than the tree is large. Give that
			// memory back to the system now, rather than minutes later.
			debug.FreeOSMemory()
		}
	})
}

func (a *App) treeChanged() {
	a.disk.outline.Generation++
	a.findUnused()
}

func (a *App) findUnused() {
	a.unused.files = nil
	a.unused.ticked = map[disk.Node]bool{}

	if a.disk.tree == nil {
		return
	}

	limit := cleaner.DaysAgo(a.cfg.Unused.Days)
	minSize := int64(a.cfg.Unused.MinSizeMB) << 20

	a.unused.files = disk.MarkUnused(a.disk.tree, limit, minSize)
}

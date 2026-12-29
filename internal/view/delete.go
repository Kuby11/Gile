package view

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"gile/internal/disk"
	"gile/internal/platform/current"
)

type deletion struct {
	nodes   []disk.Node
	forever bool // rather than to the trash
	asking  bool
}

func (a *App) askDelete(forever bool, nodes ...disk.Node) {
	a.deletion = deletion{nodes: nodes, forever: forever, asking: true}
}

func (a *App) viewDeletion(c *ui.Context) {
	d := &a.deletion
	if !d.asking {
		return
	}

	question, detail, yes := d.words()
	if confirm(c, &d.asking, question, detail, yes) {
		a.delete(d.nodes, d.forever)
	}
}

func (d *deletion) words() (question, detail, yes string) {
	name := plural(len(d.nodes), "item")
	if len(d.nodes) == 1 {
		name = "“" + d.nodes[0].Name() + "”"
	}

	var (
		size  int64
		files int
	)

	for _, node := range d.nodes {
		size += node.Size()
		files += node.Files()
	}

	contents := fmt.Sprintf("%s in %s.", disk.FormatSize(size), plural(files, "file"))

	if d.forever {
		question = fmt.Sprintf("Delete %s for good?", name)

		return question, contents + " You cannot restore it.", "Delete for good"
	}

	question = fmt.Sprintf("Move %s to the %s?", name, system.Trash)

	return question, contents + " You can restore it from there.", "Move to " + system.Trash
}

func (a *App) delete(nodes []disk.Node, forever bool) {
	remove := a.trash
	if forever {
		remove = a.erase
	}

	// Read the paths now: the tree belongs to the UI thread.
	paths := make([]string, len(nodes))
	for i, node := range nodes {
		paths[i] = node.Path()
	}

	a.busy = "Deleting…"

	a.inBackground(func() func() {
		var (
			removed []disk.Node
			problem error
		)

		for i, path := range paths {
			if err := remove(path); err != nil {
				problem = err

				continue
			}

			removed = append(removed, nodes[i])
		}

		drives := current.System().Drives()

		return func() {
			a.busy = ""
			a.disk.drives = drives
			a.showDeleted(removed, forever)

			if problem != nil {
				failed := len(nodes) - len(removed)
				a.toast = plural(failed, "item") + " could not be deleted: " + problem.Error()
			}
		}
	})
}

func (a *App) showDeleted(removed []disk.Node, forever bool) {
	var size int64

	for _, node := range removed {
		size += node.Size()
		node.Remove()
	}

	a.treeChanged()

	if forever {
		a.toast = "Freed " + disk.FormatSize(size)
	} else {
		a.toast = fmt.Sprintf("Moved %s to the %s. Empty it to free the space.", disk.FormatSize(size), system.Trash)
	}
}

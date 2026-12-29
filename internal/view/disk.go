package view

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"gile/internal/disk"
	"gile/internal/platform"
)

type diskTab struct {
	drives []platform.Drive
	target string // the drive or folder to scan

	cancel   context.CancelFunc // stops the running scan, nil when there is none
	progress *disk.Progress
	took     time.Duration

	tree      *disk.Tree // nil before the first scan
	outline   ui.OutlineState[disk.Node]
	selected  int       // a row of the outline, -1 for none
	reveal    disk.Node // to select in the next frame
	spaceMap  spaceMap
	mapHeight float32
}

func newDiskTab(drives []platform.Drive) diskTab {
	d := diskTab{drives: drives, selected: -1, mapHeight: 250}
	if len(drives) > 0 {
		d.target = drives[0].Path
	}

	return d
}

func (d *diskTab) isScanning() bool {
	return d.cancel != nil
}

func (d *diskTab) clear() {
	d.tree = nil
	d.reveal = disk.Node{}
	d.selected = -1
	d.spaceMap = spaceMap{}

	// A new generation has the outline forget the rows of the old tree.
	d.outline = ui.OutlineState[disk.Node]{Generation: d.outline.Generation + 1}
}

func (d *diskTab) show(tree *disk.Tree, took time.Duration) {
	d.clear()

	d.tree = tree
	d.took = took
	d.outline.Open.Add(tree.Root())
}

func (d *diskTab) selectedNode() disk.Node {
	if d.selected < 0 || d.selected >= d.outline.Rows() {
		return disk.Node{}
	}

	return d.outline.Item(d.selected)
}

func (a *App) viewDisk(c *ui.Context) {
	a.viewScanBar(c)

	if a.disk.isScanning() {
		a.viewProgress(c)

		return
	}

	if a.disk.tree == nil {
		message(c, "Choose a drive or a folder, then Scan to see what takes the space.")

		return
	}

	tree := func() { a.viewTree(c) }
	spaceMap := func() { a.viewSpaceMap(c) }

	ui.SplitVertical(c, &a.disk.mapHeight, tree, spaceMap).SplitSecond().Grow(1)
	a.viewStatus(c)
}

func (a *App) viewScanBar(c *ui.Context) {
	d := &a.disk

	ui.Row(c).Gap(8).Children(func() {
		ui.Select(c, &d.target, d.targets()).Label("Drive or folder").Width(240).Disabled(d.isScanning())

		if ui.Button(c, "Choose folder…").Disabled(d.isScanning()).Clicked() {
			a.chooseFolder(func(folder string) { d.target = folder })
		}

		if d.isScanning() {
			if ui.Button(c, "Stop").Clicked() {
				d.cancel()
			}
		} else {
			isBlocked := d.target == "" || a.busy != ""

			if ui.PrimaryButton(c, "Scan").Disabled(isBlocked).Clicked() {
				a.scan()
			}
		}

		ui.Spacer(c)
		a.viewDriveUse(c)
	})
}

func (d *diskTab) targets() []string {
	var targets []string

	for _, drive := range d.drives {
		targets = append(targets, drive.Path)
	}

	if d.target != "" && !slices.Contains(targets, d.target) {
		targets = append(targets, d.target)
	}

	return targets
}

func (a *App) viewDriveUse(c *ui.Context) {
	drive, ok := disk.DriveOf(a.disk.drives, a.disk.target)
	if !ok || drive.Total == 0 {
		return
	}

	free := fmt.Sprintf("%s free of %s", disk.FormatSize(drive.Free), disk.FormatSize(drive.Total))

	total := float64(drive.Total)
	levels := &ui.MeterLevels{Warning: 0.8 * total, Critical: 0.95 * total}

	ui.Text(c, free).TextColor(c.Theme().TextMuted).SingleLine()
	ui.Meter(c, float64(drive.Used()), 0, total, levels).Label("Drive use").Width(140)
}

func (a *App) viewProgress(c *ui.Context) {
	const refresh = 100 * time.Millisecond

	c.After(refresh) // the counts change without anything telling the window

	files := thousands(a.disk.progress.Files.Load())
	size := disk.FormatSize(a.disk.progress.Bytes.Load())

	ui.Column(c).Grow(1).Center().Gap(12).Children(func() {
		ui.Progress(c, -1).Label("Scanning").Width(280)
		ui.Text(c, fmt.Sprintf("%s files, %s", files, size))
	})
}

func (a *App) viewStatus(c *ui.Context) {
	ui.Text(c, a.status()).TextColor(c.Theme().TextMuted).SingleLine()
}

func (a *App) status() string {
	d := &a.disk

	if a.busy != "" {
		return a.busy
	}

	node := d.spaceMap.hovered
	if node.IsNone() {
		node = d.selectedNode()
	}

	if !node.IsNone() {
		return fmt.Sprintf("%s  (%s)", node.Path(), disk.FormatSize(node.Size()))
	}

	files := thousands(int64(d.tree.Root().Files()))
	status := fmt.Sprintf("%s files scanned in %.1f s. Click a file or folder to see what you can do with it", files, d.took.Seconds())

	if skipped := d.progress.Skipped.Load(); skipped > 0 {
		status += fmt.Sprintf(". %s folders need administrator rights and are not counted", thousands(skipped))
	}

	return status
}

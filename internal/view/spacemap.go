package view

import (
	"fmt"
	"image"

	"github.com/egoist/mygo/ui"

	"gile/internal/disk"
	"gile/internal/treemap"
)

type spaceMap struct {
	drawn   mapVersion
	tiles   []treemap.Tile
	picture *ui.Bitmap

	hovered disk.Node // under the pointer
}

// mapVersion is what the picture of a map depends on. The map is drawn again
// only when it changes, not in every frame.
type mapVersion struct {
	tree       *disk.Tree
	generation uint64
	size       image.Point // in pixels
	scale      float32
}

func (a *App) viewSpaceMap(c *ui.Context) {
	ui.Column(c).Fill().Gap(6).PaddingTop(8).Children(func() {
		viewLegend(c)

		box := ui.Box(c).Label("Space map").Grow(1).FillWidth().Clip()
		box.Draw(a.drawSpaceMap)
		a.followPointer(c, box)
	})
}

func viewLegend(c *ui.Context) {
	ui.Row(c).Gap(14).Wrap().Children(func() {
		for _, kind := range treemap.Kinds() {
			ui.Row(c).Gap(5).Children(func() {
				ui.Box(c).Size(10, 10).Radius(2).Background(ui.RGB(kind.Color.R, kind.Color.G, kind.Color.B))
				ui.Text(c, kind.Name).FontSize(12).TextColor(c.Theme().TextMuted)
			})
		}
	})
}

func (a *App) followPointer(c *ui.Context, box ui.Element) {
	spaceMap := &a.disk.spaceMap
	spaceMap.hovered = disk.Node{}

	x, y, isOver := box.PointerPosition()
	if isOver {
		spaceMap.hovered = spaceMap.at(x, y)
	}

	isClicked := box.Clicked() || box.RightClicked()
	if isClicked && !spaceMap.hovered.IsNone() {
		a.disk.openTo(spaceMap.hovered)
		a.openMenu(c, spaceMap.hovered)
	}
}

func (s *spaceMap) at(x, y float32) disk.Node {
	point := image.Pt(int(x*s.drawn.scale), int(y*s.drawn.scale))

	return treemap.At(s.tiles, point)
}

func (a *App) drawSpaceMap(p *ui.Painter, box ui.Rect) {
	d := &a.disk
	spaceMap := &d.spaceMap

	spaceMap.update(mapVersion{
		tree:       d.tree,
		generation: d.outline.Generation,
		size:       image.Pt(int(box.W*p.Scale()), int(box.H*p.Scale())),
		scale:      p.Scale(),
	})

	if spaceMap.picture == nil {
		return
	}

	p.Image(spaceMap.picture, box, ui.FillBox)
	spaceMap.drawNames(p, box)
	spaceMap.outline(p, box, d.selectedNode(), 2)
	spaceMap.outline(p, box, spaceMap.hovered, 1)
}

func (s *spaceMap) update(version mapVersion) {
	if s.drawn == version {
		return
	}

	s.drawn = version
	s.picture = nil
	s.tiles = treemap.Layout(version.tree.Root(), version.size.X, version.size.Y, float64(version.scale))

	if len(s.tiles) > 0 {
		s.picture = ui.NewBitmap(treemap.Draw(s.tiles, version.size.X, version.size.Y))
	}
}

func (s *spaceMap) drawNames(p *ui.Painter, box ui.Rect) {
	const (
		fontSize = 11
		margin   = 4
	)

	white := ui.RGB(240, 240, 240)

	for _, tile := range s.tiles {
		if !tile.Titled {
			continue
		}

		place := s.toWindow(tile.Bounds, box)
		place.H = treemap.TitleHeight
		title := fmt.Sprintf("%s (%s)", tile.Node.Name(), disk.FormatSize(tile.Node.Size()))

		p.Clip(place, 0, func() {
			p.Text(place.X+margin, place.Y+1, title, fontSize, white)
		})
	}
}

func (s *spaceMap) outline(p *ui.Painter, box ui.Rect, node disk.Node, width float32) {
	if node.IsNone() {
		return
	}

	for _, tile := range s.tiles {
		if tile.Node == node {
			p.Stroke(s.toWindow(tile.Bounds, box), ui.RGB(255, 255, 255), 0, width)

			return
		}
	}
}

func (s *spaceMap) toWindow(pixels image.Rectangle, box ui.Rect) ui.Rect {
	scale := s.drawn.scale

	return ui.Rect{
		X: box.X + float32(pixels.Min.X)/scale,
		Y: box.Y + float32(pixels.Min.Y)/scale,
		W: float32(pixels.Dx()) / scale,
		H: float32(pixels.Dy()) / scale,
	}
}

// Package treemap draws a tree of files as tiles, each as large as the file it
// stands for, inside the tiles of their folders.
package treemap

import (
	"image"
	"math"

	"gile/internal/disk"
)

type Tile struct {
	Node   disk.Node
	Bounds image.Rectangle
	Titled bool // it is large enough to show its name
}

// The sizes of tiles, in pixels on a display that is not scaled.
const (
	TitleHeight = 16 // of the bar with a folder's name
	border      = 1  // around what a folder holds

	minTitledWidth  = 48
	minTitledHeight = 34
	minBorderedSide = 10
	minTileArea     = 1.5 // smaller files are left out, as the folder's background
)

// Layout places root and what is inside it in an area of width by height
// pixels. A folder comes before what it holds. Scale is that of the display, 1.5
// for 150%.
func Layout(root disk.Node, width, height int, scale float64) []Tile {
	if root.IsNone() || width <= 0 || height <= 0 {
		return nil
	}

	l := layout{scale: scale}
	l.place(root, area{width: float64(width), height: float64(height)})

	return l.tiles
}

func At(tiles []Tile, point image.Point) disk.Node {
	for i := len(tiles) - 1; i >= 0; i-- {
		if point.In(tiles[i].Bounds) {
			return tiles[i].Node
		}
	}

	return disk.Node{}
}

type layout struct {
	scale float64
	tiles []Tile
}

func (l *layout) place(node disk.Node, tile area) {
	bounds := tile.pixels()
	if bounds.Empty() {
		return
	}

	isTitled := tile.width >= minTitledWidth*l.scale && tile.height >= minTitledHeight*l.scale
	l.tiles = append(l.tiles, Tile{Node: node, Bounds: bounds, Titled: isTitled})

	if !node.IsDir() {
		return
	}

	inside := tile
	if min(tile.width, tile.height) >= minBorderedSide*l.scale {
		inside = inside.inset(border * l.scale)
	}

	if isTitled {
		inside = inside.below(TitleHeight * l.scale)
	}

	l.placeChildren(node, inside)
}

// placeChildren shares an area among the children of a folder. It fills the
// area row by row, the largest children first, with as many in a row as keep
// the tiles closest to squares. This is known as a squarified treemap.
func (l *layout) placeChildren(folder disk.Node, free area) {
	if folder.Size() <= 0 {
		return
	}

	pixelsPerByte := free.width * free.height / float64(folder.Size())
	children := folder.Children()

	for len(children) > 0 {
		largest := float64(children[0].Size()) * pixelsPerByte
		if largest < minTileArea {
			return
		}

		row, rowArea := takeRow(children, pixelsPerByte, free.shortSide())
		children = children[len(row):]

		var strip area

		strip, free = free.cut(rowArea)

		for _, child := range row {
			var tile area

			tile, strip = strip.cutAlong(float64(child.Size())*pixelsPerByte, free)
			l.place(child, tile)
		}
	}
}

// takeRow returns the children that go in the next row along a side, and the
// area they take together. It adds children while that improves the worst tile.
func takeRow(children []disk.Node, pixelsPerByte, side float64) ([]disk.Node, float64) {
	largest := float64(children[0].Size()) * pixelsPerByte
	rowArea := largest
	worst := stretch(largest, rowArea, side)

	count := 1

	for _, child := range children[1:] {
		size := float64(child.Size()) * pixelsPerByte
		if size <= 0 {
			break
		}

		// The first child is the widest of the row, and the new one the narrowest.
		newArea := rowArea + size
		newWorst := max(stretch(largest, newArea, side), stretch(size, newArea, side))

		if newWorst > worst {
			break
		}

		rowArea, worst = newArea, newWorst
		count++
	}

	return children[:count], rowArea
}

// stretch returns how far a tile is from a square, which is 1, when it is in a
// row of some area along a side.
func stretch(tile, rowArea, side float64) float64 {
	thickness := rowArea / side
	length := tile / thickness

	return max(thickness/length, length/thickness)
}

// area is a rectangle that is not rounded to pixels, so that errors do not add
// up from one tile to the next.
type area struct {
	x, y, width, height float64
}

func (a area) shortSide() float64 {
	return min(a.width, a.height)
}

func (a area) cut(size float64) (strip, rest area) {
	strip, rest = a, a

	if a.width >= a.height {
		strip.width = min(size/a.height, a.width)
		rest.x += strip.width
		rest.width -= strip.width
	} else {
		strip.height = min(size/a.width, a.height)
		rest.y += strip.height
		rest.height -= strip.height
	}

	return strip, rest
}

func (a area) cutAlong(size float64, rest area) (tile, strip area) {
	tile, strip = a, a

	// The strip stands to the left of the rest, or lies above it.
	isStanding := rest.x > a.x
	if isStanding {
		tile.height = min(size/a.width, a.height)
		strip.y += tile.height
		strip.height -= tile.height
	} else {
		tile.width = min(size/a.height, a.width)
		strip.x += tile.width
		strip.width -= tile.width
	}

	return tile, strip
}

func (a area) inset(by float64) area {
	return area{x: a.x + by, y: a.y + by, width: a.width - 2*by, height: a.height - 2*by}
}

func (a area) below(height float64) area {
	return area{x: a.x, y: a.y + height, width: a.width, height: a.height - height}
}

// pixels rounds the edges, rather than the size, so that neighbors still touch.
func (a area) pixels() image.Rectangle {
	left, top := math.Round(a.x), math.Round(a.y)
	right, bottom := math.Round(a.x+a.width), math.Round(a.y+a.height)

	return image.Rect(int(left), int(top), int(right), int(bottom))
}

package treemap

import (
	"fmt"
	"image"
	"testing"

	"gile/internal/disk"
)

// folder builds a folder of files with the given sizes.
func folder(name string, sizes ...int64) disk.Node {
	tree := disk.NewTree(name)
	tree.Add(tree.Root(), files(sizes...))
	tree.AddUp()

	return tree.Root()
}

func files(sizes ...int64) []disk.Entry {
	entries := make([]disk.Entry, len(sizes))
	for i, size := range sizes {
		entries[i] = disk.Entry{Name: fmt.Sprintf("%d.zip", i), Size: size}
	}

	return entries
}

func TestTilesMatchSizes(t *testing.T) {
	root := folder(`D:\`, 500, 250, 125, 100, 25)
	tiles := Layout(root, 800, 400, 1)

	if len(tiles) != 6 {
		t.Fatalf("%d tiles, want the folder and its 5 files", len(tiles))
	}

	inside := float64((800 - 2*border) * (400 - 2*border - TitleHeight))

	for _, tile := range tiles[1:] {
		size := tile.Bounds.Size()
		got := float64(size.X*size.Y) / inside
		want := float64(tile.Node.Size()) / float64(root.Size())

		if got < want*0.95 || got > want*1.05 {
			t.Errorf("%s takes %.3f of the map, want %.3f", tile.Node.Name(), got, want)
		}

		if stretched := max(size.X, size.Y) / min(size.X, size.Y); stretched > 4 {
			t.Errorf("%s is a thin strip of %v", tile.Node.Name(), size)
		}
	}
}

func TestTilesDoNotOverlap(t *testing.T) {
	sizes := make([]int64, 300)
	for i := range sizes {
		sizes[i] = int64(1000 - 3*i)
	}

	tiles := Layout(folder(`D:\`, sizes...), 640, 360, 1.5)
	area := image.Rect(0, 0, 640, 360)

	for i, tile := range tiles[1:] {
		if !tile.Bounds.In(area) {
			t.Errorf("%s at %v leaves the map", tile.Node.Name(), tile.Bounds)
		}

		for _, other := range tiles[i+2:] {
			if tile.Bounds.Overlaps(other.Bounds) {
				t.Fatalf("%s at %v overlaps %s at %v", tile.Node.Name(), tile.Bounds, other.Node.Name(), other.Bounds)
			}
		}
	}
}

func TestAt(t *testing.T) {
	tree := disk.NewTree(`D:\`)
	root := tree.Root()
	added := tree.Add(root, append(files(100, 50), disk.Entry{Name: "inner", IsDir: true}))
	tree.Add(added[2], files(200))
	tree.AddUp()

	tiles := Layout(root, 400, 300, 1)

	for _, tile := range tiles {
		if tile.Node.IsDir() {
			continue
		}

		middle := tile.Bounds.Min.Add(tile.Bounds.Size().Div(2))
		if got := At(tiles, middle); got != tile.Node {
			t.Errorf("at %v is %s, want %s", middle, got.Name(), tile.Node.Name())
		}
	}

	if title := At(tiles, image.Pt(5, 5)); title != root {
		t.Errorf("the title bar belongs to %s, want the root", title.Name())
	}

	if outside := At(tiles, image.Pt(500, 5)); !outside.IsNone() {
		t.Errorf("outside the map is %s", outside.Name())
	}
}

func TestLayoutOfNothing(t *testing.T) {
	if tiles := Layout(disk.Node{}, 100, 100, 1); tiles != nil {
		t.Error("tiles without a tree")
	}

	if tiles := Layout(folder("empty"), 100, 100, 1); len(tiles) != 1 {
		t.Errorf("%d tiles for an empty folder, want its own", len(tiles))
	}

	if tiles := Layout(folder("zeros", 0, 0), 100, 100, 1); len(tiles) != 1 {
		t.Errorf("%d tiles for empty files, want only the folder's", len(tiles))
	}
}

func TestDraw(t *testing.T) {
	tiles := Layout(folder(`D:\`, 100), 200, 100, 1)
	picture := Draw(tiles, 200, 100)

	middle := picture.RGBAAt(100, 58)
	corner := picture.RGBAAt(2, 20)

	if middle.B <= corner.B {
		t.Errorf("the middle of a tile %v is not brighter than its corner %v", middle, corner)
	}

	if colorOf("A.ZIP") != colorOf("b.zip") || colorOf("a.zip") == colorOf("a.unknown") {
		t.Error("colors do not follow the kind of file")
	}
}

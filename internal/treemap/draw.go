package treemap

import (
	"image"
	"image/color"
	"image/draw"
)

var (
	folderColor = color.RGBA{R: 58, G: 58, B: 58, A: 255}
	borderColor = color.RGBA{R: 30, G: 30, B: 30, A: 255}
)

// Draw paints the tiles in an image of width by height pixels. It leaves out
// the names, which the window writes with the fonts of the system.
func Draw(tiles []Tile, width, height int) *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, width, height))

	for _, tile := range tiles {
		if tile.Node.IsDir() {
			drawFolder(picture, tile.Bounds)
		} else {
			drawFile(picture, tile.Bounds, colorOf(tile.Node.Name()))
		}
	}

	return picture
}

func drawFolder(picture *image.RGBA, bounds image.Rectangle) {
	draw.Draw(picture, bounds, image.NewUniform(borderColor), image.Point{}, draw.Src)
	draw.Draw(picture, bounds.Inset(1), image.NewUniform(folderColor), image.Point{}, draw.Src)
}

// drawFile paints a tile as a cushion, bright in the middle and dark at the
// edges, so that neighbors of the same color stand apart without lines.
func drawFile(picture *image.RGBA, bounds image.Rectangle, base color.RGBA) {
	const (
		middleLight = 1.1
		edgeShade   = 0.42 // for each of the two directions
	)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		vertical := fromMiddle(y, bounds.Min.Y, bounds.Max.Y)
		offset := picture.PixOffset(bounds.Min.X, y)

		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			horizontal := fromMiddle(x, bounds.Min.X, bounds.Max.X)
			light := middleLight - edgeShade*(horizontal*horizontal+vertical*vertical)

			picture.Pix[offset] = lit(base.R, light)
			picture.Pix[offset+1] = lit(base.G, light)
			picture.Pix[offset+2] = lit(base.B, light)
			picture.Pix[offset+3] = 255
			offset += 4
		}
	}
}

// fromMiddle returns where a pixel is between two edges: 0 in the middle, and 1
// or -1 at the edges.
func fromMiddle(pixel, from, to int) float32 {
	middle := float32(from+to-1) / 2
	half := float32(to-from) / 2

	return (float32(pixel) - middle) / half
}

func lit(channel uint8, light float32) uint8 {
	return uint8(min(float32(channel)*light, 255))
}

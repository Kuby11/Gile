package treemap

import (
	"image/color"
	"path/filepath"
	"strings"
)

type Kind struct {
	Name       string
	Color      color.RGBA
	extensions string // separated by spaces
}

// Kinds returns the groups in the order a legend shows them. The last one is
// for all other files.
func Kinds() []Kind {
	return kinds
}

var kinds = []Kind{
	{
		Name:       "Programs",
		Color:      color.RGBA{R: 226, G: 110, B: 20, A: 255},
		extensions: ".exe .dll .msi .msix .appx .node .pyd .ocx .jar .apk .cab .winmd",
	},
	{
		Name:       "System",
		Color:      color.RGBA{R: 38, G: 170, B: 58, A: 255},
		extensions: ".sys .mui .cat .inf .manifest .etl .evtx .dmp .log .tmp .dat",
	},
	{
		Name:       "Archives and disks",
		Color:      color.RGBA{R: 112, G: 112, B: 255, A: 255},
		extensions: ".zip .rar .7z .gz .tar .tgz .xz .zst .bz2 .iso .img .vhd .vhdx .vdi .vmdk .wim .esd",
	},
	{
		Name:       "Videos",
		Color:      color.RGBA{R: 206, G: 58, B: 120, A: 255},
		extensions: ".mp4 .mkv .avi .mov .webm .wmv .flv .m4v .mpg .mpeg .ts",
	},
	{
		Name:       "Pictures",
		Color:      color.RGBA{R: 30, G: 144, B: 235, A: 255},
		extensions: ".jpg .jpeg .png .gif .bmp .webp .tif .tiff .heic .svg .psd .raw .ico",
	},
	{
		Name:       "Music",
		Color:      color.RGBA{R: 24, G: 190, B: 170, A: 255},
		extensions: ".mp3 .flac .wav .ogg .m4a .aac .wma .opus",
	},
	{
		Name:       "Documents and code",
		Color:      color.RGBA{R: 196, G: 190, B: 30, A: 255},
		extensions: ".pdf .doc .docx .xls .xlsx .ppt .pptx .txt .md .csv .html .css .js .json .xml .go .py .cs .c .h .cpp .java .map",
	},
	{
		Name:       "App and game data",
		Color:      color.RGBA{R: 150, G: 60, B: 215, A: 255},
		extensions: ".pak .bin .db .sqlite .asar .assets .bundle .ress .resource .bank .cache .pack .idx .lib .a .pdb",
	},
	{
		Name:  "Other",
		Color: color.RGBA{R: 112, G: 112, B: 112, A: 255},
	},
}

var colors = colorsByExtension()

func colorsByExtension() map[string]color.RGBA {
	colors := map[string]color.RGBA{}

	for _, kind := range kinds {
		for _, extension := range strings.Fields(kind.extensions) {
			colors[extension] = kind.Color
		}
	}

	return colors
}

func colorOf(name string) color.RGBA {
	extension := strings.ToLower(filepath.Ext(name))

	fileColor, ok := colors[extension]
	if !ok {
		other := kinds[len(kinds)-1]

		return other.Color
	}

	return fileColor
}

package view

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	folderSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">
		<path d="M1.5 3.5a1 1 0 0 1 1-1h3.6l1.6 1.8h5.8a1 1 0 0 1 1 1v7.2a1 1 0 0 1-1 1h-11a1 1 0 0 1-1-1z"/>
	</svg>`

	fileSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="black" stroke-width="1.2">
		<path d="M3.5 1.6h5.6l3.4 3.4v9.4h-9zM9 1.6V5h3.5"/>
	</svg>`
)

var (
	folderIcon = ui.MustParseSVG([]byte(folderSVG))
	fileIcon   = ui.MustParseSVG([]byte(fileSVG))
)

func message(c *ui.Context, text string) {
	ui.Column(c).Grow(1).Center().Children(func() {
		ui.Text(c, text).TextColor(c.Theme().TextMuted)
	})
}

func confirm(c *ui.Context, open *bool, question, detail, yes string) bool {
	const yesButton = 1

	answer := ui.AlertDialogWith(c, open, question, detail,
		ui.AlertButton{Label: "Cancel"},
		ui.AlertButton{Label: yes, Destructive: true},
	)

	return answer == yesButton
}

func numberInput(c *ui.Context, value *int, lowest, highest int, label string) bool {
	number := float64(*value)
	input := ui.NumberInput(c, &number, float64(lowest), float64(highest), 1).Label(label).Width(124)

	*value = int(number)

	return input.Changed()
}

// formatDate writes a Unix time as a day, or "" for 0, the time of an empty
// folder.
func formatDate(unix int64) string {
	if unix == 0 {
		return ""
	}

	return time.Unix(unix, 0).Format("2006-01-02")
}

func plural(count int, thing string) string {
	if count == 1 {
		return "1 " + thing
	}

	return fmt.Sprintf("%s %ss", thousands(int64(count)), thing)
}

// thousands writes a count with separators, as 1,234,567.
func thousands(count int64) string {
	digits := strconv.FormatInt(count, 10)

	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}

	return digits
}

//go:build linux

// Package linux is the Linux side of the app. What it does not define comes from
// the portable package.
package linux

import (
	"gile/internal/platform"
	"gile/internal/platform/portable"
)

type System struct {
	portable.System
}

func (System) Info() platform.Info {
	return platform.Info{
		Name:        "Linux",
		FileManager: "File Manager",
		Trash:       "Trash",
	}
}

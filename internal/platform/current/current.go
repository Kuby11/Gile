// Package current picks the system the app is built for.
package current

import "gile/internal/platform"

func System() platform.System {
	return system
}

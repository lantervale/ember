package css

import (
	"fmt"
	"math"

	"github.com/lantervale/ember/internal/values"
)

// SystemHex is the system colour of that name here in the light scheme, as #rrggbb: Windows has some of its own.
func SystemHex(name string) string {
	named, known := values.SystemColour(name)
	if !known {
		panic("no system colour is named " + name)
	}

	channel := func(c float64) int { return int(math.Round(c * values.RGBScale)) }
	light := named.Light

	return fmt.Sprintf("#%02x%02x%02x", channel(light.R), channel(light.G), channel(light.B))
}

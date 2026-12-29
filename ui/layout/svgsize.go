package layout

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// svgAsks is what the svg element e asks to be sized by, whatever a rule says of its box, as
// Chrome has it: its width and height attributes, and their proportions where it has both, else
// those of its viewBox, which its picture asks for.
func svgAsks(e *dom.Node, st *computed.Computed, picture box.Intrinsic) box.Intrinsic {
	asks := box.Intrinsic{
		Width:  svgLength(e, "width", st),
		Height: svgLength(e, "height", st),
		Ratio:  picture.Ratio,
	}

	switch {
	case asks.Width > 0 && asks.Height > 0:
		asks.Ratio = asks.Width / asks.Height
	case asks.Width > 0 && asks.Ratio > 0:
		asks.Height = asks.Width / asks.Ratio
	case asks.Height > 0 && asks.Ratio > 0:
		asks.Width = asks.Height * asks.Ratio
	}

	return asks
}

// svgLength is the length that the attribute name of e writes, in points: 0 for none, for a
// percentage, which is of the room, and for a unit that is not read here.
func svgLength(e *dom.Node, name string, st *computed.Computed) float32 {
	written, _ := e.Attr(name)
	written = strings.ToLower(strings.TrimSpace(written))
	number := strings.TrimRight(written, "abcdefghijklmnopqrstuvwxyz%")

	length, err := strconv.ParseFloat(number, 32)
	if err != nil || length < 0 {
		return 0
	}

	return float32(length) * pointsPer(written[len(number):], st)
}

// pointsPer is how many points a unit is on a box of style st, 0 for one that is not read here.
func pointsPer(unit string, st *computed.Computed) float32 {
	const inch = 96

	switch unit {
	case "", "px":
		return 1
	case "em":
		return st.Font.Size
	case "in":
		return inch
	case "cm":
		return inch / 2.54
	case "mm":
		return inch / 25.4
	case "q":
		return inch / 101.6
	case "pt":
		return inch / 72.0
	case "pc":
		return inch / 6
	}

	return 0
}

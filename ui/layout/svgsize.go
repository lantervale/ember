package layout

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// least stands for a length of 0 that is written, as an svg has that only holds what others show:
// box.Intrinsic has 0 for none.
const least = math.SmallestNonzeroFloat32

// lengthOf is the length v, 0 for least.
func lengthOf(v float32) float32 {
	if v <= least {
		return 0
	}

	return v
}

// svgAsks is what the svg element e asks to be sized by, whatever a rule says of its box, as
// Chrome has it: its width and height attributes, and their proportions where neither is 0, else
// those of its viewBox, which picture asks for, held to the width where it has both.
func svgAsks(e *dom.Node, st *computed.Computed, fonts box.Fonts, picture box.Intrinsic) box.Intrinsic {
	asks := box.Intrinsic{
		Width:  svgLength(e, "width", st, fonts),
		Height: svgLength(e, "height", st, fonts),
		Ratio:  picture.Ratio,
	}

	switch {
	case asks.Width > least && asks.Height > least:
		asks.Ratio = asks.Width / asks.Height
	case asks.Ratio <= 0:
	case asks.Width > 0:
		asks.Height = max(asks.Width/asks.Ratio, least)
	case asks.Height > 0:
		asks.Width = max(asks.Height*asks.Ratio, least)
	}

	return asks
}

// svgLength is the length that the attribute name of e writes, in points, least for one of 0: 0
// where it writes none, a percentage, which is of the room, or a unit that is not read here.
func svgLength(e *dom.Node, name string, st *computed.Computed, fonts box.Fonts) float32 {
	written, _ := e.Attr(name)
	written = strings.ToLower(strings.TrimSpace(written))
	number := strings.TrimRight(written, "abcdefghijklmnopqrstuvwxyz%")

	length, err := strconv.ParseFloat(number, 32)
	unit := pointsPer(written[len(number):], e, st, fonts)
	if err != nil || length < 0 || unit <= 0 {
		return 0
	}

	return max(float32(length)*unit, least)
}

// pointsPer is how many points a unit is on e, of style st, 0 for one that is not read here.
func pointsPer(unit string, e *dom.Node, st *computed.Computed, fonts box.Fonts) float32 {
	const inch = 96

	switch unit {
	case "", "px":
		return 1
	case "em":
		return st.Font.Size
	case "rem":
		return rootFontSize(e)
	case "ex":
		return fonts.Metrics(st.Font).XHeight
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

// rootFontSize is the font-size of the page e is in.
func rootFontSize(e *dom.Node) float32 {
	found := float32(0)
	for above := e; above != nil; above = dom.ParentOf(above) {
		if st := dom.Data(above).Style; st != nil {
			found = st.Font.Size
		}
	}

	return found
}

// relaySvgsInRem flags the svg elements whose attributes size them in rem, where the font-size of
// the page changed since the last layout: no style of theirs need have.
func (r *Retained) relaySvgsInRem(root *dom.Node) {
	if r.rem == rootFontSize(root) {
		return
	}

	for e := range r.nodes {
		if dom.TagOf(e) == dom.Svg && (inRem(e, "width") || inRem(e, "height")) {
			relay(e)
		}
	}
}

func inRem(e *dom.Node, name string) bool {
	written, _ := e.Attr(name)

	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(written)), "rem")
}

//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// heldValues are the longhands whose computed value an element's style holds
// with nothing lost, a keyword or a number: ComputedValue writes them from there,
// where any other costs the element's cascade worked out again. A length is not
// one, nor a longhand whose style keeps less than Chrome writes, as display.
// TestHeldValuesReadAsTheCascadeGivesThem holds the two ways to each other for
// each: a longhand comes in here once it passes there.
//
//nolint:gochecknoglobals,goconst // the longhands' names
var heldValues = map[string]bool{
	"backface-visibility":   true,
	"caption-side":          true,
	"content-visibility":    true,
	"direction":             true,
	"flex-direction":        true,
	computed.PropFlexWrap:   true,
	"image-rendering":       true,
	"isolation":             true,
	"mix-blend-mode":        true,
	"object-fit":            true,
	computed.PropOpacity:    true,
	computed.PropOrder:      true,
	propOverflowX:           true,
	propOverflowY:           true,
	"overscroll-behavior-x": true,
	"overscroll-behavior-y": true,
	"position":              true,
	"table-layout":          true,
	computed.PropTextAlign:  true,
	"text-transform":        true,
	"unicode-bidi":          true,
	propVisibility:          true,
	"word-break":            true,
	computed.PropZIndex:     true,
}

const (
	propOverflowX  = "overflow-x"
	propOverflowY  = "overflow-y"
	propVisibility = "visibility"
	kwClipped      = "clip"
)

var _ = writes(propVisibility, visibilityText, whileMoving)

func visibilityText(s *computed.Computed) string {
	switch {
	case s.Collapse:
		return "collapse"
	case s.Visible:
		return kwVisible
	default:
		return kwHidden
	}
}

// heldValue is the value of the longhand name on element, restyled, as its style
// holds it, false where the cascade has to give it.
func heldValue(element cascade.StyledElement, name string) (string, bool) {
	if !heldValues[name] || !element.Styled() {
		return "", false
	}

	style, moves := element.MovingStyle(name)
	if !moves {
		style = element.Style()
	}
	text := textOf(name, style)

	return text, text != ""
}

// textOf is the longhand name of the style s as getComputedStyle writes it, "" for one
// that s cannot give.
func textOf(name string, s *computed.Computed) string {
	if write := movingText[name]; write != nil {
		return write(s)
	}

	return writtenMoving(name, s)
}

// scrollingFixed writes an overflow left visible beside an axis that is neither
// visible nor clip as it computes there: auto.
func scrollingFixed(
	on cascade.ElementRead,
	set *cascade.InspectedElement,
	out map[string]cascadedValue,
) {
	across := map[string]string{
		propOverflowX: propOverflowY,
		propOverflowY: propOverflowX,
	}
	fixed := map[string]cascadedValue{}
	for name, other := range across {
		value, asked := out[name]
		if !asked || value.text != kwVisible {
			continue
		}

		beside := map[string]cascadedValue{}
		if given, known := out[other]; known {
			beside[other] = given
		} else {
			own, inherited := valuesOf(on, set, []string{other})
			inherit(set, inherited, own)
			beside = own
		}
		if text := beside[other].text; text != kwVisible && text != kwClipped {
			fixed[name] = cascadedValue{text: kwAuto, declared: value.declared}
		}
	}
	for name, value := range fixed {
		out[name] = value
	}
}

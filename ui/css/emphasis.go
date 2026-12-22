package css

import (
	"errors"
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	shortEmphasis        = "text-emphasis"
	propEmphasisStyle    = "text-emphasis-style"
	propEmphasisColor    = "text-emphasis-color"
	propEmphasisPosition = "text-emphasis-position"
	kwFilled             = "filled"
	kwOpen               = "open"
	kwSesame             = "sesame"
	kwOver               = "over"
	kwUnder              = "under"
)

var (
	_ = writes(propEmphasisStyle, func(s *computed.Computed) string { return s.EmphasisStyle }, always)
	_ = writes(propEmphasisPosition, func(s *computed.Computed) string { return s.EmphasisPosition }, always)
	_ = writes(propEmphasisColor, colourOf(func(s *computed.Computed) color.Color { return s.EmphasisColor }), always)
	_ = specifiedForm(propEmphasisPosition, emphasisPositionForm)
	_ = writesShorthand(shortEmphasis, func(v []string) string { return v[0] + " " + v[1] })
)

//nolint:gochecknoglobals // text-emphasis-style's shapes
var emphasisShapes = []string{"dot", kwCircle, "double-circle", "triangle", kwSesame}

var (
	errEmphasisStyle    = errors.New("expected none, a string, or filled or open and a shape")
	errEmphasisPosition = errors.New("expected auto, or over or under, and right or left")
)

// emphasisMarks are a text-emphasis-style's fill and shape as given, ""
// for one left out.
type emphasisMarks struct {
	fill, shape string
}

// readEmphasisStyle reads filled or open, and a shape, either first.
func readEmphasisStyle(v []Component) (emphasisMarks, error) {
	var marks emphasisMarks
	for _, c := range v {
		word := lowerWord(c)
		switch {
		case c.Kind != Ident:
			return emphasisMarks{}, errEmphasisStyle
		case (word == kwFilled || word == kwOpen) && marks.fill == "":
			marks.fill = word
		case slices.Contains(emphasisShapes, word) && marks.shape == "":
			marks.shape = word
		default:
			return emphasisMarks{}, errEmphasisStyle
		}
	}
	if len(v) == 0 {
		return emphasisMarks{}, errEmphasisStyle
	}

	return marks, nil
}

func checkEmphasisStyle(v []Component) error {
	given := items(v)
	if len(given) == 1 && (given[0].Kind == String || isWord(given[0], kwNone)) {
		return nil
	}
	_, err := readEmphasisStyle(given)

	return err
}

// emphasisStyleOf is text-emphasis-style's computed value, as Chrome
// writes it: a missing shape is the writing mode's, circle across and
// sesame down; filled goes unsaid.
func emphasisStyleOf(x *ctx, v []Component) string {
	given := items(v)
	if given[0].Kind == String {
		return cssString(given[0].Text)
	}
	if isWord(given[0], kwNone) {
		return kwNone
	}

	marks, _ := readEmphasisStyle(given)
	shape := marks.shape
	if shape == "" {
		shape = kwCircle
		if x.c.Mode.Vertical() {
			shape = kwSesame
		}
	}
	if marks.fill == kwOpen {
		return kwOpen + " " + shape
	}

	return shape
}

// readEmphasisPosition reads auto, or over or under with right or left
// beside it, right going unsaid.
func readEmphasisPosition(v []Component) (string, error) {
	given := items(v)
	if len(given) == 1 && isWord(given[0], kwAuto) {
		return kwAuto, nil
	}

	side, across := "", ""
	for _, c := range given {
		word := lowerWord(c)
		switch {
		case (word == kwOver || word == kwUnder) && side == "":
			side = word
		case (word == kwRight || word == kwLeft) && across == "":
			across = word
		default:
			return "", errEmphasisPosition
		}
	}
	if side == "" {
		return "", errEmphasisPosition
	}
	if across == kwLeft {
		return side + " " + kwLeft, nil
	}

	return side, nil
}

func checkEmphasisPosition(v []Component) error {
	_, err := readEmphasisPosition(v)

	return err
}

func emphasisPositionOf(_ *ctx, v []Component) string {
	position, _ := readEmphasisPosition(v)

	return position
}

// emphasisPositionForm is a specified text-emphasis-position as Chrome
// serializes it.
func emphasisPositionForm(v []Component) string {
	position, err := readEmphasisPosition(v)
	if err != nil {
		return specified("", v)
	}

	return position
}

// expandEmphasis reads text-emphasis: a style and a colour, in either
// order, each at most once.
func expandEmphasis(v []Component, out map[string][]Component) error {
	var marks []Component
	for _, c := range items(v) {
		if _, taken := out[propEmphasisColor]; !taken && colorTerm(c) == nil {
			out[propEmphasisColor] = []Component{c}
			continue
		}
		marks = append(marks, c)
	}
	if len(marks) == 0 {
		return nil
	}
	if err := checkEmphasisStyle(marks); err != nil {
		return err
	}
	out[propEmphasisStyle] = marks

	return nil
}

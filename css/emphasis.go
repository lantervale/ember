package css

import (
	"errors"
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

const (
	kwFilled = "filled"
	kwOpen   = computed.WordOpen
	kwSesame = computed.WordSesame
	kwOver   = "over"
	kwUnder  = "under"
)

var (
	_ = writes(computed.PropEmphasisStyle, func(s *computed.Computed) string { return s.EmphasisStyle }, always)
	_ = writes(computed.PropEmphasisPosition, func(s *computed.Computed) string { return s.EmphasisPosition }, always)
	_ = writes(computed.PropEmphasisColor, colourOf(func(s *computed.Computed) color.Color { return s.EmphasisColor }),
		always)
	_ = specifiedForm(computed.PropEmphasisPosition, emphasisPositionForm)
	_ = writesShorthand(computed.ShortEmphasis, func(v []string) string { return v[0] + " " + v[1] })
)

//nolint:gochecknoglobals // text-emphasis-style's shapes
var emphasisShapes = []string{"dot", kwCircle, "double-circle", "triangle", kwSesame}

var (
	errEmphasisStyle    = errors.New("expected none, a string, or filled or open and a shape")
	errEmphasisPosition = errors.New("expected auto, or over or under, and right or left")
)

// readEmphasisStyle reads filled or open, and a shape, either first.
func readEmphasisStyle(v []Component) (values.EmphasisMarks, error) {
	var marks values.EmphasisMarks
	for _, c := range v {
		word := lowerWord(c)
		switch {
		case c.Kind != Ident:
			return values.EmphasisMarks{}, errEmphasisStyle
		case (word == kwFilled || word == kwOpen) && marks.Fill == "":
			marks.Fill = word
		case slices.Contains(emphasisShapes, word) && marks.Shape == "":
			marks.Shape = word
		default:
			return values.EmphasisMarks{}, errEmphasisStyle
		}
	}
	if len(v) == 0 {
		return values.EmphasisMarks{}, errEmphasisStyle
	}

	return marks, nil
}

// emphasisDeclared is a text-emphasis-style given in Go, as CSS writes it.
func emphasisDeclared(e values.Emphasis) string {
	switch {
	case e.None:
		return kwNone
	case e.Quoted:
		return e.Text
	case e.Marks.Fill == "" || e.Marks.Shape == "":
		return e.Marks.Fill + e.Marks.Shape
	}

	return e.Marks.Fill + " " + e.Marks.Shape
}

func checkEmphasisStyle(v []Component) error {
	given := items(v)
	if len(given) == 1 && (given[0].Kind == String || isWord(given[0], kwNone)) {
		return nil
	}
	_, err := readEmphasisStyle(given)

	return err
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

func emphasisPositionOf(v []Component) string {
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
		if _, taken := out[computed.PropEmphasisColor]; !taken && colorTerm(c) == nil {
			out[computed.PropEmphasisColor] = []Component{c}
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
	out[computed.PropEmphasisStyle] = marks

	return nil
}

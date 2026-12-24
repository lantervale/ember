package css

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// calc-size() (decision 0177): a size keyword's size, the size a box would take
// with it, worked on by a calculation in which size stands for it. ui reads the
// calculations whose size is a sum of a multiple of size and a length-percentage,
// and lays it out in height.

func isCalcSize(c Component) bool {
	return c.Kind == Function && strings.EqualFold(c.Text, "calc-size")
}

// calcSizeArgs is calc-size()'s basis and its calculation, without whitespace.
func calcSizeArgs(c Component) (Component, []Component, bool) {
	args := items(c.Args)
	for i, a := range args {
		if a.Kind == Comma {
			if i != 1 || i+1 >= len(args) {
				return Component{}, nil, false
			}
			return args[0], c.Args[indexAfterComma(c.Args):], true
		}
	}
	return Component{}, nil, false
}

// indexAfterComma is where the arguments after their first comma start.
func indexAfterComma(args []Component) int {
	for i, a := range args {
		if a.Kind == Comma {
			return i + 1
		}
	}
	return len(args)
}

// withSize is a calculation as a calc() with size the length px.
func withSize(calc []Component, px float64) Component {
	return Component{Token: Token{Kind: Function, Text: fnCalc}, Args: substituteSize(calc, px)}
}

func substituteSize(cs []Component, px float64) []Component {
	out := make([]Component, len(cs))
	for i, c := range cs {
		switch {
		case isWord(c, "size"):
			out[i] = Component{Token: Token{Kind: Dimension, Num: px, Unit: "px",
				Text: strconv.FormatFloat(px, 'g', -1, 64)}}
		case len(c.Args) > 0:
			c.Args = substituteSize(c.Args, px)
			out[i] = c
		default:
			out[i] = c
		}
	}
	return out
}

// bentOnSize reports a calculation that is no line through size: size in
// a math function but calc(), which only a calculation layout works out
// whole reads right.
func bentOnSize(cs []Component) bool {
	for _, c := range cs {
		if c.Kind == Function && !strings.EqualFold(c.Text, fnCalc) && mentionsSize(c.Args) {
			return true
		}
		if bentOnSize(c.Args) {
			return true
		}
	}
	return false
}

// sizeAsTerm is a calculation with size the anchor-size() of
// style.CalcSizeName, which layout answers with the basis's size.
func sizeAsTerm(cs []Component) []Component {
	out := make([]Component, len(cs))
	for i, c := range cs {
		switch {
		case isWord(c, "size"):
			out[i] = Component{Token: Token{Kind: Function, Text: computed.CalcSizeName}}
		case len(c.Args) > 0:
			c.Args = sizeAsTerm(c.Args)
			out[i] = c
		default:
			out[i] = c
		}
	}
	return out
}

// sizeTerm is the size of a calc-size() as a term of its calculation.
func sizeTerm() Dim { return values.SizeTerm() }

func mentionsSize(cs []Component) bool {
	for _, c := range cs {
		if isWord(c, "size") || mentionsSize(c.Args) {
			return true
		}
	}
	return false
}

// calcSizeTerm checks calc-size(): a basis (a sizing keyword, any, a
// length-percentage or another calc-size()) and a calculation of lengths and
// percentages in which size stands for the basis's size, as Chrome 157 reads it.
func calcSizeTerm(c Component) error {
	if !isCalcSize(c) {
		return fmt.Errorf("expected calc-size(), found %q", c.String())
	}
	basis, calc, ok := calcSizeArgs(c)
	if !ok {
		return fmt.Errorf("calc-size() takes a basis and a calculation")
	}
	switch {
	case isWord(basis, "auto", kwMinContent, "max-content", kwFitContent, kwStretch):
	case isWord(basis, "any"):
		if mentionsSize(calc) {
			return fmt.Errorf("calc-size(any, …) has no size to use")
		}
	case isCalcSize(basis):
		if err := calcSizeTerm(basis); err != nil {
			return err
		}
	default:
		if err := sizeLP(basis); err != nil {
			return err
		}
	}
	return lengthPercent(withSize(calc, 1))
}

// contentCalcSize checks a flex-basis's calc-size() of content, the one
// property that takes content as its basis.
func contentCalcSize(c Component) error {
	if !isCalcSize(c) {
		return fmt.Errorf("expected calc-size(), found %q", c.String())
	}
	basis, calc, ok := calcSizeArgs(c)
	if !ok || !isWord(basis, kwContent) {
		return fmt.Errorf("calc-size() takes a basis and a calculation")
	}

	return lengthPercent(withSize(calc, 1))
}

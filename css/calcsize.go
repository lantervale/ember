package css

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// calc-size() (decision 0177): a size keyword's size, the size a box would take
// with it, worked on by a calculation in which size stands for it. ui reads the
// calculations whose size is a sum of a multiple of size and a length-percentage,
// and lays it out in height.

// sizeWord stands for the basis's size in a calc-size()'s calculation.
const sizeWord = "size"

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

// calcSizeWritten writes c, a calc-size(), as its specified value serializes: its
// basis, then its calculation simplified as another is, size in it left as it is;
// false for anything else, and for one that holds what a specified calculation does
// not simplify.
func calcSizeWritten(c Component) (string, bool) {
	basis, calculation, ok := calcSizeTree(c)
	if !ok {
		return "", false
	}

	from, ok := specifiedBasis(basis)
	if !ok {
		return "", false
	}

	return "calc-size(" + from + ", " + calcText(calculation, true) + ")", true
}

// calcSizeTree is the basis of c, a calc-size(), and its calculation simplified; false
// for anything else, and for a calculation that is not read.
func calcSizeTree(c Component) (Component, *calcNode, bool) {
	if !isCalcSize(c) {
		return Component{}, nil, false
	}
	basis, calc, ok := calcSizeArgs(c)
	if !ok {
		return Component{}, nil, false
	}

	scope := mathScope{names: map[string]bool{sizeWord: true}}
	size, ok := scope.sumOf(calc)
	if !ok {
		return Component{}, nil, false
	}

	return basis, simplifyCalc(size), true
}

// calcSizeMultipliesOut reports whether c is a calc-size() a style keeps in fewer steps
// than written: one that multiplies a sum with size in it, (100px + size) * 1.3, or
// something by one.
func calcSizeMultipliesOut(c Component) bool {
	_, calculation, ok := calcSizeTree(c)

	return ok && multipliesOut(calculation)
}

func multipliesOut(n *calcNode) bool {
	isProduct := n.kind == calcProductNode
	for _, kid := range n.kids {
		isSum := kid.kind == calcSumNode
		isOne := kid.kind == calcLeaf && kid.unit == "" && kid.num == 1
		if isProduct && (isSum || isOne) || multipliesOut(kid) {
			return true
		}
	}

	return false
}

// calcSizeComputed writes c, a calc-size(), as its computed value serializes: as its
// specified value with its lengths in px on the element; false where calcSizeWritten is.
func (x *readBack) calcSizeComputed(c Component) (string, bool) {
	if !isCalcSize(c) {
		return "", false
	}
	c.Args = x.inPixels(c.Args)

	return calcSizeWritten(c)
}

// inPixels is v with each length in it, its functions' included, in px on the element.
func (x *readBack) inPixels(v []Component) []Component {
	out := slices.Clone(v)
	for i, c := range out {
		out[i].Args = x.inPixels(c.Args)
		if c.Kind != Dimension {
			continue
		}

		d, err := parseDim(c)
		if err != nil || d.Type() != typeLength {
			continue
		}
		px := d.Absolute(x.Units(&d)).Px
		out[i].Token = Token{
			Kind: Dimension,
			Text: decimal(float32(px)),
			Num:  px,
			Unit: "px",
		}
	}

	return out
}

// specifiedBasis writes a calc-size()'s basis: a word, another calc-size(), or a
// length with no calc() around it.
func specifiedBasis(basis Component) (string, bool) {
	if basis.Kind == Ident {
		return strings.ToLower(basis.Text), true
	}
	if isCalcSize(basis) {
		return calcSizeWritten(basis)
	}

	length, ok := mathScope{}.sumOf([]Component{basis})
	if !ok {
		return "", false
	}

	return calcText(simplifyCalc(length), true), true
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
		case isWord(c, sizeWord):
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
		case isWord(c, sizeWord):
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
		if isWord(c, sizeWord) || mentionsSize(c.Args) {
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
	case basis.Kind == Number:
		return fmt.Errorf("calc-size() takes a basis with a unit, found %q", basis.String())
	default:
		if err := sizeLP(basis); err != nil {
			return err
		}
	}
	return lengthPercent(withSize(calc, 1))
}

// mostCalcSizeTerm checks a max-width's or a max-height's calc-size(), which has no
// auto to start from.
func mostCalcSizeTerm(c Component) error {
	basis, _, ok := calcSizeArgs(c)
	if isCalcSize(c) && ok && isWord(basis, kwAuto) {
		return errors.New("a max size's calc-size() takes no auto")
	}

	return calcSizeTerm(c)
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

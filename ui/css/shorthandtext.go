//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// shorthandText writes a shorthand's value as getComputedStyle reads it,
// from the computed values of its longhands, in shorthands' order; "" for
// values it cannot write as one. A shorthand without an entry is not
// read. Each family of shorthands adds its entries from its own file,
// through writesShorthand.
//
//nolint:gochecknoglobals // the shorthands' writers
var shorthandText = map[string]func(values []string) string{}

// writesShorthand registers write as the shorthand name's writer. A
// family's file calls it in the declaration of a blank variable:
//
//	var _ = writesShorthand("margin", fourSidesText)
//
//nolint:unparam // the result lets a blank variable's declaration call it
func writesShorthand(name string, write func(values []string) string) bool {
	shorthandText[name] = write
	return true
}

// declaredShorthandText writes a shorthand's value as a declaration block says it,
// from its longhands' specified values in shorthands' order, where Chrome's declared
// form of the shorthand is not its computed one (text-decoration is "underline" in
// a block, "none solid rgb(0, 0, 0)" from getComputedStyle): ShorthandOf reads it
// first, the computed path never. "" for values it cannot write as one.
//
//nolint:gochecknoglobals // the shorthands' declared writers
var declaredShorthandText = map[string]func(values []string) string{}

// writesDeclaredShorthand registers write as the shorthand name's declared
// writer, as writesShorthand does for the computed one; a family's file calls
// it as the program starts, in a blank variable's function:
//
//	var _ = func() bool { writesDeclaredShorthand("text-decoration", textDecorationText); return true }()
func writesDeclaredShorthand(name string, write func(values []string) string) {
	declaredShorthandText[name] = write
}

// shorthandValue is the shorthand name of the element written from its longhands'
// computed values, false for a shorthand without a writer. A shorthand of
// logical sides reads the physical longhands the element's flow puts them on.
func (ins Inspector) shorthandValue(name string) (string, bool) {
	write, ok := shorthandText[name]
	if !ok {
		return "", false
	}

	long := properties.Shorthands[name]
	if properties.FlowShorthands[name] {
		f := properties.FlowOf(ins.of.style())
		long = make([]string, len(properties.Shorthands[name]))
		for place, l := range properties.Shorthands[name] {
			long[place] = f.Physical(l)
		}
	}

	values := ins.cascaded(long)
	texts := make([]string, len(long))
	for place, l := range long {
		texts[place] = values[l].text
	}
	return write(texts), true
}

// fourSidesText is top, right, bottom and left as few as say them: left
// left out when it is right, bottom when it is top too, right when all
// four are one.
func fourSidesText(v []string) string {
	top, right, bottom, left := v[0], v[1], v[2], v[3]
	switch {
	case top == right && right == bottom && bottom == left:
		return top
	case top == bottom && right == left:
		return top + " " + right
	case right == left:
		return top + " " + right + " " + bottom
	}
	return strings.Join(v, " ")
}

// pairText is two values, one when both are the same.
func pairText(v []string) string {
	if v[0] == v[1] {
		return v[0]
	}
	return v[0] + " " + v[1]
}

var _ = func() bool {
	for _, name := range []string{computed.ShortMargin, computed.ShortPadding, kwInset, computed.ShortScrollPadding,
		computed.ShortScrollMargin,
		computed.ShortBorderWidth, computed.ShortBorderStyle, computed.PropBorderColor} {
		writesShorthand(name, fourSidesText)
	}
	for _, name := range []string{computed.ShortMarginInline, computed.ShortMarginBlock, computed.ShortPaddingInline,
		computed.ShortPaddingBlock,
		computed.ShortInsetInline, computed.ShortInsetBlock, computed.ShortScrollPaddingInline,
		computed.ShortScrollPaddingBlock, computed.ShortScrollMarginInline,
		computed.ShortScrollMarginBlock, computed.ShortOverflow, computed.ShortOverscroll} {
		writesShorthand(name, pairText)
	}
	return true
}()

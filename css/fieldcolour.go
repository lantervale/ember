package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// FieldColour reads the value of a field that asks for a colour as Chrome does: a name exactly as
// it is, a hex or a function with blanks and comments round it. A colour made of others, or that
// waits for an element, says none.
func (languageStyleReader) FieldColour(value string) (values.Color, bool) {
	c, alone := lone(value)
	if !alone {
		return values.Color{}, false
	}

	if c.Kind == Ident {
		return namedFieldColour(c, value)
	}
	if c.Kind == Function {
		return functionFieldColour(c)
	}
	plain, err := plainColourOf(c)

	return plain.SRGB(), err == nil
}

// lone is the one component that text holds, false where it holds more or none.
func lone(text string) (Component, bool) {
	text = preprocess(text)
	p := parser{src: text, toks: Tokenize(text), browser: true}
	var held []Component
	for p.peek().Kind != EOF {
		if c := p.component(); c.Kind != Whitespace {
			held = append(held, c)
		}
	}
	if len(held) != 1 {
		return Component{}, false
	}

	return held[0], true
}

func namedFieldColour(c Component, written string) (values.Color, bool) {
	accent := strings.HasPrefix(strings.ToLower(written), "accentcolor") // the system's own, which a page is not told
	if c.Text != written || accent {
		return values.Color{}, false
	}
	if system, ok := systemColourOf(c); ok {
		return system.Eval(values.Env{}).SRGB(), true
	}
	plain, err := plainColourOf(c)

	return plain.SRGB(), err == nil
}

func functionFieldColour(c Component) (values.Color, bool) {
	name := strings.ToLower(c.Text)
	_, channels := values.FunctionSpaces[name]
	relative := slices.ContainsFunc(c.Args, func(arg Component) bool { return isWord(arg, "from") })
	if !channels && name != fnColor || relative {
		return values.Color{}, false
	}

	x, err := readColour(c, false)
	if err != nil {
		return values.Color{}, false
	}
	plain, fixed := x.(values.Plain)

	return plain.C.SRGB(), fixed
}

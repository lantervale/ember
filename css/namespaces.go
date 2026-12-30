package css

import (
	"strings"

	"github.com/lantervale/ember/internal/selectors"
)

// namespaces read the selectors of a sheet by what its @namespace rules declare: the namespace of
// a name without a prefix, nil for any, and that of each prefix. A nil one declares nothing.
type namespaces struct {
	byDefault *selectors.Space
	prefixes  map[string]*selectors.Space
	// within is set for the selectors an :is() or one of its kin was given: the default says
	// nothing of the element they are of, unless they name it.
	within bool
	// strict refuses an :is() or a :where() given any selector that is none, which else leaves it out:
	// @supports asks for all of it.
	strict bool
}

// declaring is ns with one more declared, the default for the prefix "": the last of a prefix
// counts.
func (ns *namespaces) declaring(space selectors.Space) *namespaces {
	out := &namespaces{prefixes: map[string]*selectors.Space{}}
	if ns != nil {
		out.strict = ns.strict
		out.byDefault = ns.byDefault
		for prefix, declared := range ns.prefixes {
			out.prefixes[prefix] = declared
		}
	}

	if space.Prefix == "" {
		out.byDefault = &space
	} else {
		out.prefixes[space.Prefix] = &space
	}

	return out
}

// inside reads the selectors a pseudo-class of ns's was given.
func (ns *namespaces) inside() *namespaces {
	if ns == nil || ns.within {
		return ns
	}

	in := *ns
	in.within = true

	return &in
}

// strictly is ns, strict.
func (ns *namespaces) strictly() *namespaces {
	out := namespaces{}
	if ns != nil {
		out = *ns
	}
	out.strict = true

	return &out
}

func (ns *namespaces) ofDefault() *selectors.Space {
	if ns == nil {
		return nil
	}

	return ns.byDefault
}

func (ns *namespaces) of(prefix Component) (*selectors.Space, *SelectorError) {
	if prefix.Text == "" {
		return ns.ofDefault(), nil
	}
	if ns != nil {
		if space, declared := ns.prefixes[prefix.Text]; declared {
			return space, nil
		}
	}

	return nil, selErr(prefix, "no @namespace declares the prefix %q", prefix.Text)
}

// saysNothing reports whether a namespace asked for by its prefix is what a name without one asks for.
func (ns *namespaces) saysNothing(space *selectors.Space) bool {
	byDefault := ns.ofDefault()
	if space == nil || byDefault == nil {
		return space == byDefault
	}

	return space.Address == byDefault.Address
}

// spelled is the selectors cs with the default namespace asked for by each of their elements that is
// given no type, by the prefix "", which no sheet can write: an & that stands for them stands for
// that too.
func (ns *namespaces) spelled(cs []Component) []Component {
	if ns.ofDefault() == nil {
		return cs
	}

	byDefault := []Component{{Token: Token{Kind: Ident}}, delimiter("|"), delimiter("*")}
	out := make([]Component, 0, len(cs)+len(byDefault))
	for i, c := range cs {
		starts := i == 0 || cs[i-1].Kind == Comma || compoundStarts(cs[i-1])
		untyped := c.Kind != Comma && !compoundStarts(c) && !isIdentOrStar(c) && !isDelim(c, "|")
		if starts && untyped {
			out = append(out, byDefault...)
		}
		out = append(out, c)
	}

	return out
}

func delimiter(text string) Component { return Component{Token: Token{Kind: Delim, Text: text}} }

// prefixAt is how many of cs the namespace before a name takes, with its bar: *| for any, | for
// none, or a prefix; 0 without one. named reports whether a component is such a name.
func prefixAt(cs []Component, named func(Component) bool) int {
	bar := func(i int) bool { return i < len(cs) && isDelim(cs[i], "|") }
	name := func(i int) bool { return i < len(cs) && named(cs[i]) }

	switch {
	case bar(0) && name(1):
		return 1
	case len(cs) > 0 && (cs[0].Kind == Ident || isDelim(cs[0], "*")) && bar(1) && name(2):
		return 2
	}

	return 0
}

// asked is the namespace the prefix cs, as long as prefixAt says, asks for: nil for any.
func (ns *namespaces) asked(cs []Component) (*selectors.Space, *SelectorError) {
	switch {
	case len(cs) == 1:
		return &selectors.Space{}, nil
	case isDelim(cs[0], "*"):
		return nil, nil
	}

	return ns.of(cs[0])
}

func isIdent(c Component) bool { return c.Kind == Ident }

func isIdentOrStar(c Component) bool { return isIdent(c) || isDelim(c, "*") }

// undeclared reads selectors out of any sheet, where no prefix is declared.
func undeclared() *namespaces { return nil }

// namespace reads an @namespace rule: a prefix, or none for the default, and an address. It stands
// before any rule but @import, @namespace and @layer statements.
func (p *parser) namespace(t Token) {
	prelude, block := p.prelude()
	if block {
		p.skipBlock()
	}

	space, ok := namespaceDeclared(items(prelude))
	switch {
	case block || !ok:
		p.warnf(t.Pos, "@namespace takes a prefix, if any, and an address")
	case p.depth > 0 || p.begun:
		p.warnf(t.Pos, "@namespace after other rules, or in a block, is ignored, as browsers ignore it")
	default:
		p.names = p.names.declaring(space)
		p.named = true
		kept := sourceText(p.sheet)
		kept.declares = append(kept.declares, space)

		return
	}
	p.refuse()
}

func namespaceDeclared(cs []Component) (selectors.Space, bool) {
	var space selectors.Space
	if len(cs) == 2 && isIdent(cs[0]) {
		space.Prefix = cs[0].Text
		cs = cs[1:]
	}
	if len(cs) != 1 {
		return space, false
	}

	c := cs[0]
	named := c.Kind == String || c.Kind == URL || c.Kind == Function && strings.EqualFold(c.Text, "url")
	space.Address = addressOf(c)

	return space, named
}

// besides reads selectors by what the sheets of one rule each, sheets, declare, as a rule put among
// them is read.
func besides(sheets []*Sheet) ParseOption {
	return func(p *parser) {
		for _, s := range sheets {
			for _, space := range sourceText(s).declares {
				p.names = p.names.declaring(space)
			}
		}
	}
}

// namespaceRules writes the @namespace rules that declare spaces, each on a line of its own.
func namespaceRules(spaces []selectors.Space) string {
	var b strings.Builder
	for _, space := range spaces {
		b.WriteString("@namespace ")
		if space.Prefix != "" {
			b.WriteString(selectors.Identifier(space.Prefix) + " ")
		}
		b.WriteString("url(" + selectors.Quoted(space.Address) + ");\n")
	}

	return b.String()
}

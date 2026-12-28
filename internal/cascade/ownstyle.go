package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// takenStyle is a rules.Style as the cascade applies it, made once for all its elements:
// its declarations without those whose property does not take their value, refused, and
// those the part of the element they are for does not take, strays.
type takenStyle struct {
	parts           []rules.Conditional
	refused, strays []*rules.Declaration
}

func takenOf(s *rules.Style) *takenStyle {
	taken, _ := s.Index(takeStyle).(*takenStyle)

	return taken
}

func takeStyle(s *rules.Style) any {
	taken := &takenStyle{}
	for _, part := range s.StyleParts() {
		kept, refused := takenAmong(part.Declarations)
		taken.refused = append(taken.refused, refused...)
		if part.Of != "" {
			strays := straysOf(part.Of, kept)
			taken.strays = append(taken.strays, strays...)
		}
		taken.parts = append(taken.parts, rules.Conditional{
			Of:           part.Of,
			Condition:    part.Condition,
			Declarations: kept,
		})
	}

	return taken
}

// straysOf are the declarations among declared that the part of an element does not take.
// The cascade passes over them (cascadeFor).
func straysOf(part string, declared []*rules.Declaration) []*rules.Declaration {
	var strays []*rules.Declaration
	for _, d := range declared {
		if !properties.TakesProperty(part, d.Name()) {
			strays = append(strays, d)
		}
	}

	return strays
}

// saysOf reports whether a style n is given, its own or a base style, has declarations for
// the part of it.
func saysOf(n *dom.Node, part string) bool {
	says := false
	look := func(s *rules.Style) {
		says = says || slices.ContainsFunc(s.StyleParts(), func(c rules.Conditional) bool { return c.Of == part })
	}

	rules.BaseStyles(n, look)
	before, after := rules.Pieces(n)
	for _, pieces := range [2][]rules.Piece{before, after} {
		for _, p := range pieces {
			if p.Style != nil {
				look(p.Style)
			}
		}
	}

	return says
}

// takenAmong is typed without the declarations their property does not take, and the
// first of each it leaves out.
func takenAmong(typed []*rules.Declaration) ([]*rules.Declaration, []*rules.Declaration) {
	var kept, refused []*rules.Declaration
	for together := range keptTogether(typed) {
		if d := refusedOf(together); d != nil {
			refused = append(refused, d)
			continue
		}
		kept = append(kept, together...)
	}

	return kept, refused
}

// appendOwn adds to list the declarations n alone is given that hold, in
// the order they were written: those of its style attribute (text) among the typed ones
// (rules.Pieces), without any whose property does not take its value.
func appendOwn(list []*rules.Declaration, n *dom.Node, text []rules.Declaration) []*rules.Declaration {
	before, after := rules.Pieces(n)

	list = appendPieces(list, before, n)
	for i := range text {
		list = append(list, &text[i])
	}

	return appendPieces(list, after, n)
}

// appendOwnOf adds to list the declarations n alone is given for the part of it that hold.
func appendOwnOf(list []*rules.Declaration, n *dom.Node, part string) []*rules.Declaration {
	before, after := rules.Pieces(n)
	for _, pieces := range [2][]rules.Piece{before, after} {
		for _, p := range pieces {
			if p.Style != nil {
				list = appendHolding(list, p.Style, n, part)
			}
		}
	}

	return list
}

// appendHolding adds to list the declarations of s for the part of n, "" for n itself, that
// hold.
func appendHolding(list []*rules.Declaration, s *rules.Style, n *dom.Node, part string) []*rules.Declaration {
	for _, c := range takenOf(s).parts {
		if c.Of == part && holdsOn(n, c.Condition) {
			list = append(list, c.Declarations...)
		}
	}

	return list
}

func appendPieces(list []*rules.Declaration, pieces []rules.Piece, n *dom.Node) []*rules.Declaration {
	for _, p := range pieces {
		if p.Style == nil {
			list = appendTaken(list, p.Plain)
			continue
		}
		list = appendHolding(list, p.Style, n, "")
	}

	return list
}

// appendTaken adds to list the typed declarations their property takes.
func appendTaken(list, typed []*rules.Declaration) []*rules.Declaration {
	for together := range keptTogether(typed) {
		if refusedOf(together) == nil {
			list = append(list, together...)
		}
	}

	return list
}

// appendBaseStyles adds to list the declarations of n's base styles for the part of it,
// "" for n itself, that hold, the later winning.
func appendBaseStyles(list []*rules.Declaration, n *dom.Node, part string) []*rules.Declaration {
	rules.BaseStyles(n, func(s *rules.Style) { list = appendHolding(list, s, n, part) })

	return list
}

// baseStyles adds n's base styles to the matched, those for the part of it, "" for n: over every rule of the default
// look and under all that is the author's, the important declarations as the others.
func (m *matcher) baseStyles(n *dom.Node, part string) {
	from := len(m.decls)
	m.decls = appendBaseStyles(m.decls, n, part)
	m.group(from, applied{level: agentNormal, Inline: true})
}

// warnRefused warns of the typed declarations of n whose property does not take
// their value, which the cascade leaves out (appendOwn).
func (r *restyler) warnRefused(n *dom.Node) {
	before, after := rules.Pieces(n)
	for _, pieces := range [][]rules.Piece{before, after} {
		for _, p := range pieces {
			if p.Style != nil {
				r.warnOfStyle(n, p.Style)
				continue
			}
			for together := range keptTogether(p.Plain) {
				if d := refusedOf(together); d != nil {
					r.warnOf(n, []*rules.Declaration{d})
				}
			}
		}
	}

	rules.BaseStyles(n, func(s *rules.Style) { r.warnOfStyle(n, s) })
}

func (r *restyler) warnOfStyle(n *dom.Node, s *rules.Style) {
	taken := takenOf(s)
	r.warnOf(n, taken.refused)
	for _, d := range taken.strays {
		r.warns = append(r.warns, rules.Warning{
			File: describe(n) + " style",
			Pos:  d.Pos(),
			Msg:  "a placeholder does not take " + d.Name() + ", only a color and an opacity",
		})
	}
}

func (r *restyler) warnOf(n *dom.Node, refused []*rules.Declaration) {
	for _, d := range refused {
		r.warns = append(r.warns, rules.Warning{
			File: describe(n) + " style",
			Pos:  d.Pos(),
			Msg:  refusal(d),
		})
	}
}

// learnBelow learns the variables named by the elements to restyle under n, itself
// among them: the registry is made once, before any of them is styled. All under an
// element that moved are read, as they may come from another Document (moved).
func (r *restyler) learnBelow(n *dom.Node, moved bool) {
	if n.IsText() {
		return
	}

	data := dom.Data(n)
	moved = moved || slices.Contains(data.Changed, dom.Moved)
	// One without a style and without a change is in a hidden part, and was read.
	unknown := moved || data.Style == nil && data.Dirty != 0
	if unknown || data.Dirty&dom.DirtyStyle != 0 {
		r.learnStyled(n)
	}
	if !unknown && data.Dirty&(dom.DirtyDescendant|dom.DirtyTree) == 0 {
		return
	}

	if unknown {
		for child := range dom.ChildrenOf(n) {
			r.learnBelow(child, moved)
		}
	} else {
		for marked := dom.MarkedOf(n); marked.More(); {
			r.learnBelow(marked.Child(), moved)
		}
	}
	for _, c := range dom.Carried(n) {
		r.learnBelow(c, moved)
	}
}

// learnStyled learns the variables the typed style of n names.
func (r *restyler) learnStyled(n *dom.Node) {
	if r.env.variables == nil {
		return
	}

	before, after := rules.Pieces(n)
	for _, pieces := range [][]rules.Piece{before, after} {
		for _, p := range pieces {
			if p.Style != nil {
				r.env.variables.learn(p.Style.Variables())
				continue
			}
			for _, d := range p.Plain {
				r.env.variables.learn(d.Variables())
			}
		}
	}

	rules.BaseStyles(n, func(s *rules.Style) { r.env.variables.learn(s.Variables()) })
}

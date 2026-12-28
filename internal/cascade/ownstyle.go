package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// takenStyle is a rules.Style as the cascade applies it, made once for all its elements:
// its declarations without those whose property does not take their value, refused.
type takenStyle struct {
	parts   []rules.Conditional
	refused []*rules.Declaration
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
		taken.parts = append(taken.parts, rules.Conditional{
			Condition:    part.Condition,
			Declarations: kept,
		})
	}

	return taken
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

func appendPieces(list []*rules.Declaration, pieces []rules.Piece, n *dom.Node) []*rules.Declaration {
	for _, p := range pieces {
		if p.Style == nil {
			list = appendTaken(list, p.Plain)
			continue
		}
		for _, part := range takenOf(p.Style).parts {
			if holdsOn(n, part.Condition) {
				list = append(list, part.Declarations...)
			}
		}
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

// appendBaseStyles adds to list the declarations of n's base styles that hold, the
// later winning.
func appendBaseStyles(list []*rules.Declaration, n *dom.Node) []*rules.Declaration {
	rules.BaseStyles(n, func(s *rules.Style) {
		for _, part := range takenOf(s).parts {
			if holdsOn(n, part.Condition) {
				list = append(list, part.Declarations...)
			}
		}
	})

	return list
}

// baseStyles adds n's base styles to the matched: over every rule of the default
// look and under all that is the author's, the important declarations as the others.
func (m *matcher) baseStyles(n *dom.Node) {
	from := len(m.decls)
	m.decls = appendBaseStyles(m.decls, n)
	m.group(from, applied{level: agentNormal, Inline: true})
}

// warnRefused warns of the typed declarations of n whose property does not take
// their value, which the cascade leaves out (appendOwn).
func (r *restyler) warnRefused(n *dom.Node) {
	before, after := rules.Pieces(n)
	for _, pieces := range [][]rules.Piece{before, after} {
		for _, p := range pieces {
			if p.Style != nil {
				r.warnOf(n, takenOf(p.Style).refused)
				continue
			}
			for together := range keptTogether(p.Plain) {
				if d := refusedOf(together); d != nil {
					r.warnOf(n, []*rules.Declaration{d})
				}
			}
		}
	}

	rules.BaseStyles(n, func(s *rules.Style) { r.warnOf(n, takenOf(s).refused) })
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

	for child := range dom.ChildrenOf(n) {
		r.learnBelow(child, moved)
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

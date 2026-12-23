package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/rules"
)

// scope reads an @scope rule: a start, an end after to, both in ( ), and
// a block whose rules apply in the scope. Its start is relative to the
// rule it stands in, and its end to its root, which its block's & is,
// weighing nothing.
func (p *parser) scope(t Token, in scope) {
	start := p.i - 1
	prelude, block := p.prelude()
	if !block {
		p.warnf(t.Pos, "@scope has no { block }")
		return
	}
	parts := rules.ScopeParts{
		Written: strings.TrimSpace(join(prelude)),
		Parent:  in.scoped,
	}
	cs := items(prelude)
	ok := true
	if len(cs) > 0 && cs[0].Kind == LParen {
		parts.Start, ok = p.scopeSelectors(cs[0], in.nest)
		cs = cs[1:]
	}
	if ok && len(cs) == 2 && isWord(cs[0], "to") && cs[1].Kind == LParen {
		parts.End, ok = p.scopeSelectors(cs[1], inScope())
		cs = cs[2:]
	}
	switch {
	case !ok:
		p.skipBlock()
		return
	case len(cs) > 0:
		p.warnf(t.Pos, "@scope: %q is no scope; the rule is dropped", parts.Written)
		p.skipBlock()
		return
	}
	outer := in
	in.scoped, in.nest = rules.NewScope(parts), inScope()
	if p.holding > 0 {
		p.block(in)
		return
	}
	from := len(p.sheet.Rules)
	p.holding++
	p.block(in)
	p.holding--
	p.written(start, from, outer, "")
}

// scopeSelectors reads the selector list of an @scope's start or end,
// relative to n; a browser's sheet drops a list naming only namespaces
// ui reads no @namespace for without a word.
func (p *parser) scopeSelectors(c Component, n *nesting) ([]Selector, bool) {
	list := n.resolve(trim(c.Args))
	if p.browser {
		if list = matched(list); list == nil {
			return nil, false
		}
	}
	sels, err := parseSelectors(list)
	if err == nil {
		for _, s := range sels {
			if s.PseudoElement() != "" {
				err = selErr(c, "::%s in @scope", s.PseudoElement())
			}
		}
	}
	if err != nil {
		p.warnf(err.Pos, "@scope: %s; the rule is dropped", err.Msg)
		return nil, false
	}
	return sels, true
}

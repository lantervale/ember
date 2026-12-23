package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/conditions"
)

const (
	kwScrollState = "scroll-state"
	kwBlockStart  = "block-start"
	kwBlockEnd    = "block-end"
	kwInlineStart = "inline-start"
	kwInlineEnd   = "inline-end"
	kwBlock       = "block"
	kwInline      = "inline"
)

// scrollStateFeatures are the words each scroll-state() feature takes.
//
//nolint:gochecknoglobals // lookup table
var scrollStateFeatures = map[string][]string{
	conditions.Stuck: {kwNone, kwTop, kwRight, kwBottom, kwLeft, kwBlockStart, kwBlockEnd, kwInlineStart, kwInlineEnd},
	conditions.Scrollable: {kwNone, kwTop, kwRight, kwBottom, kwLeft, kwBlockStart, kwBlockEnd, kwInlineStart, kwInlineEnd,
		"x", "y", kwBlock, kwInline},
	conditions.Snapped: {kwNone, "x", "y", kwBlock, kwInline, kwBoth},
	conditions.WasScrolled: {kwNone, kwTop, kwRight, kwBottom, kwLeft, kwBlockStart, kwBlockEnd, kwInlineStart,
		kwInlineEnd, "x", "y", kwBlock, kwInline},
}

// scrollStateQuery reads scroll-state(): one feature, or conditions on
// several in parentheses.
func (p *mediaParser) scrollStateQuery(fn Component) conditions.Condition {
	inner := items(fn.Args)
	if len(inner) > 0 && (inner[0].Kind == LParen || isWord(inner[0], "not")) {
		p.inScrollState = true
		cond, ok := p.condition(inner, true)
		p.inScrollState = false
		if !ok {
			p.warn(fn.Pos, "@container: %s is no scroll-state query; its query never holds", fn.String())
			return conditions.Unknown()
		}
		return *cond
	}
	return p.scrollStateFeature(fn, inner)
}

// scrollStateFeature reads stuck, snapped or scrollable, alone or with
// one of its words.
func (p *mediaParser) scrollStateFeature(at Component, toks []Component) conditions.Condition {
	unknown := func() conditions.Condition {
		p.warn(at.Pos, "@container: %s is no scroll-state feature ui answers; the condition never holds",
			strings.TrimSpace(join(toks)))
		return conditions.Unknown()
	}
	if len(toks) == 0 || toks[0].Kind != Ident {
		return unknown()
	}
	name := strings.ToLower(toks[0].Text)
	allowed, ok := scrollStateFeatures[name]
	if !ok {
		return unknown()
	}
	switch {
	case len(toks) == 1:
		return conditions.Scroll(name, "")
	case len(toks) == 3 && toks[1].Kind == Colon && toks[2].Kind == Ident:
		word := strings.ToLower(toks[2].Text)
		if slices.Contains(allowed, word) {
			return conditions.Scroll(name, word)
		}
	}
	return unknown()
}

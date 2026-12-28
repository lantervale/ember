package css

import (
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
)

// ParseRules reads a stylesheet as Parse does, each of its top-level
// rules a sheet of its own, in order: a style rule, or an at-rule with
// what it holds. Text gives each its own text back, and Join makes one
// sheet of them again. It is for a sheet whose rules are added and
// removed one at a time, as a page's scripts do.
func ParseRules(name, src string, opts ...ParseOption) ([]*Sheet, []Warning) {
	src = preprocess(src) // the names of the sheets are parts of the text they keep
	p := parser{file: name, src: src, toks: Tokenize(src)}
	for _, o := range opts {
		o(&p)
	}
	from := ""
	if name != "" {
		p.origin = rules.InDirectory(path.Dir(name))
	}
	if p.from != "" {
		if at, err := url.Parse(p.from); err == nil {
			p.origin, from = rules.AtAddress(at), p.from
		} else {
			p.warnf(Pos{Line: 1, Col: 1}, "the sheet's address %q is no address: %v", p.from, err)
		}
	}
	at := cursor{src: src, pos: Pos{Line: 1, Col: 1}}
	var parts []*Sheet
	for {
		for k := p.peek().Kind; k == Whitespace || k == CDO || k == CDC; k = p.peek().Kind {
			p.next()
		}
		if p.peek().Kind == EOF {
			return parts, p.warns
		}
		start := at.offset(p.peek().Pos)
		first := p.i
		p.sheet = &Sheet{Name: name, AsBrowser: p.browser, Address: from, Origin: p.origin, Source: &sheetText{}}
		p.item(scope{})
		if brace, opens := blockOf(p.toks[first:p.i]); opens {
			sourceText(p.sheet).block = at.offset(brace.Pos) - start
		}
		sourceText(p.sheet).rule = strings.TrimSpace(at.src[start:at.offset(p.peek().Pos)])
		parts = append(parts, p.sheet)
	}
}

// cursor finds where the tokens of src stand in it, asked in order.
type cursor struct {
	src string
	i   int
	pos Pos
}

// offset is where pos is in the text, the text's end for one past it.
func (c *cursor) offset(pos Pos) int {
	for c.i < len(c.src) && (c.pos.Line < pos.Line || c.pos.Line == pos.Line && c.pos.Col < pos.Col) {
		r, w := utf8.DecodeRuneInString(c.src[c.i:])
		c.i += w
		if r == '\n' {
			c.pos = Pos{Line: c.pos.Line + 1, Col: 1}
		} else {
			c.pos.Col++
		}
	}
	return c.i
}

// blockOf is the token opening the block of a rule's tokens toks: the
// first { outside any parentheses or brackets. False for a rule
// without a block.
func blockOf(toks []Token) (Token, bool) {
	depth := 0
	for _, t := range toks {
		opens := t.Kind == Function || t.Kind == LParen || t.Kind == LBracket
		closes := t.Kind == RParen || t.Kind == RBracket
		if opens {
			depth++
		}
		if closes {
			depth--
		}
		if t.Kind == LBrace && depth == 0 {
			return t, true
		}
	}
	return Token{}, false
}

// nestedFrom is r in a sheet that holds its sheet's nests base places
// further on.
func nestedFrom(r rules.SheetRule, base int) rules.SheetRule {
	if r.Nest > 0 {
		r.Nest += base
	}
	return r
}

// Join is sheets as one sheet, the rules of each after those of the one
// before, as if their texts followed each other in one file: a layer two
// of them name is one layer. media, when it says something, is a media
// query list every rule stands in, as the media attribute of a style
// element; what it gets wrong is the warnings. The sheet is read as a
// browser's, and from the address, of the first.
func Join(name, media string, sheets []*Sheet) (*Sheet, []Warning) {
	kept := &sheetText{joined: sheets}
	out := &Sheet{Name: name, Source: kept}
	var within []int
	asked, warns := mediaAsked(name, media, sheets)
	if asked != nil {
		out.Media, within = append(out.Media, asked), []int{0}
		kept.within = asked.Written()
	}
	for at, s := range sheets {
		if at == 0 {
			out.AsBrowser, out.Address, out.Origin = s.AsBrowser, s.Address, s.Origin
		}
		named := len(out.Layers)
		layers := make([]int, len(s.Layers))
		for i, full := range s.Layers {
			full = strings.ReplaceAll(full, anonymous, fmt.Sprint(anonymous, at, "-"))
			layers[i] = slices.Index(out.Layers, full) + 1
			if layers[i] == 0 {
				out.Layers = append(out.Layers, full)
				layers[i] = len(out.Layers)
			}
		}
		out.Importing = out.Importing || s.Importing
		base, nests := len(out.Media), len(kept.nests)
		out.Media = append(out.Media, s.Media...)
		kept.nests = append(kept.nests, sourceText(s).nests...)
		for _, imp := range sourceText(s).imports {
			media := slices.Clone(within)
			for _, m := range imp.media {
				media = append(media, base+m)
			}
			imp.media = media
			if imp.layer > 0 {
				imp.layer = layers[imp.layer-1]
			}
			if imp.layers > 0 {
				imp.layers = slices.Max(layers[:imp.layers])
			} else {
				imp.layers = named
			}
			imp.rules += len(out.Rules)
			kept.imports = append(kept.imports, imp)
		}
		for _, r := range s.Rules {
			if len(r.Media) > 0 || within != nil {
				moved := make([]int, 0, len(within)+len(r.Media))
				moved = append(moved, within...)
				for _, m := range r.Media {
					moved = append(moved, base+m)
				}
				r.Media = moved
			}
			if r.Layer > 0 {
				r.Layer = layers[r.Layer-1]
			}
			out.Rules = append(out.Rules, nestedFrom(r, nests))
		}
		out.Keyframes = append(out.Keyframes, keyframesWithin(s.Keyframes, within, base)...)
		takeDefinitions(out, s, placement{outer: within, base: base, layers: layers})
		out.Faces, out.Palettes = append(out.Faces, facesIn(s.Faces, layers, 0)...), append(out.Palettes, s.Palettes...)
		out.CounterStyles, out.PositionTries = append(out.CounterStyles,
			counterStylesWithin(s.CounterStyles, within, base)...), append(out.PositionTries, s.PositionTries...)
	}
	return out, warns
}

// mediaAsked is the media query list media says, read as the first of sheets
// was, with what it gets wrong; nil when it says nothing.
func mediaAsked(name, media string, sheets []*Sheet) (*conditions.List, []Warning) {
	if strings.TrimSpace(media) == "" {
		return nil, nil
	}

	var opts []ParseOption
	if len(sheets) > 0 && sheets[0].AsBrowser {
		opts = append(opts, Browser())
	}

	asked, warns := Parse(name, "@media "+media+" {}", opts...)
	if len(asked.Media) == 0 {
		return nil, warns
	}

	return asked.Media[0], warns
}

// facesIn are faces put in another sheet, whose layers places has each
// of theirs at, within for those in no layer of theirs: that sheet's
// layer an import puts them in, 0 for none.
func facesIn(faces []rules.SheetFontFace, places []int, within int) []rules.SheetFontFace {
	out := make([]rules.SheetFontFace, 0, len(faces))
	for _, f := range faces {
		if f.Layer > 0 {
			f.Layer = places[f.Layer-1]
		} else {
			f.Layer = within
		}
		out = append(out, f)
	}

	return out
}

// placeIn is the place places gives layer at, 0 for none.
func placeIn(places []int, at int) int {
	if at <= 0 {
		return 0
	}

	return places[at-1]
}

// keyframesWithin is ks in a sheet that holds their media query lists
// base places further on, each inside the lists outer too.
func keyframesWithin(ks []rules.SheetKeyframes, outer []int, base int) []rules.SheetKeyframes {
	out := make([]rules.SheetKeyframes, len(ks))
	for i, k := range ks {
		k.Media = append(slices.Clone(outer), k.Media...)
		for j := len(outer); j < len(k.Media); j++ {
			k.Media[j] += base
		}
		out[i] = k
	}

	return out
}

// counterStylesWithin is keyframesWithin for @counter-style rules.
func counterStylesWithin(styles []rules.SheetCounterStyle, outer []int, base int) []rules.SheetCounterStyle {
	out := make([]rules.SheetCounterStyle, len(styles))
	for i, r := range styles {
		r.Media = append(slices.Clone(outer), r.Media...)
		for j := len(outer); j < len(r.Media); j++ {
			r.Media[j] += base
		}
		out[i] = r
	}
	return out
}

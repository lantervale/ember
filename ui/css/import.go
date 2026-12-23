package css

import (
	"fmt"
	"slices"
	"strings"
)

// Import is an @import rule a browser follows: URL is the sheet it
// names, resolved as the sheet's url()s are (Sheet.URL).
type Import struct {
	URL string
	Pos Pos
	// media are the media query lists it stands in, as places in its
	// sheet's list: its own last; layer is its layer, as a place from 1
	// in its sheet's list, 0 for none.
	media []int
	layer int
	// layers and rules count its sheet's layers named and rules read
	// before it: where what it imports stands.
	layers, rules int
}

// Imports are the sheet's @import rules a browser follows, in order:
// those written before any rule but @charset and @layer statements,
// whose supports() holds. Imported puts the sheets they name in their
// places.
func (s *Sheet) Imports() []Import { return s.written.imports }

// Imported is the sheet with the sheet each of its imports names in
// its place, sheets[i] for Imports()[i]: its rules as if they stood
// where the @import is, under its media query list and in its layer,
// its layers named there, inside the import's own. A nil sheet, one not
// there (on its way, failed, a cycle), imports nothing. Each of sheets
// is one whose own imports are already in it.
func (s *Sheet) Imported(sheets []*Sheet) *Sheet {
	out := beforeImports(s)
	own := make([]int, len(s.layers))
	named := 0
	nameOwn := func(upto int) {
		for ; named < upto; named++ {
			own[named] = out.declared(s.layers[named])
		}
	}
	type placed struct {
		imp   Import
		sheet *Sheet
		media int
		nests int
		as    []int
	}
	var put []placed
	for i, imp := range s.written.imports {
		nameOwn(imp.layers)
		if i >= len(sheets) || sheets[i] == nil { //nolint:gosec // i is checked against sheets first
			continue
		}
		in := sheets[i] //nolint:gosec // i is checked against sheets above
		prefix := ""
		if imp.layer > 0 {
			prefix = s.layers[imp.layer-1] + "."
		}
		as := out.declaredUnder(prefix, i, in.layers)
		put = append(put, placed{imp: imp, sheet: in, media: len(out.media), nests: len(out.written.nests), as: as})
		out.palettes = append(out.palettes, in.palettes...)
		out.Keyframes = append(out.Keyframes, keyframesWithin(in.Keyframes, imp.media, len(out.media))...)
		out.written.nests = append(out.written.nests, in.written.nests...)
		out.CounterStyles, out.media, out.PositionTries = append(out.CounterStyles,
			counterStylesWithin(in.CounterStyles, imp.media, len(out.media))...), append(out.media, in.media...),
			append(out.PositionTries, in.PositionTries...)
	}
	nameOwn(len(s.layers))
	ownRule := func(r sheetRule) sheetRule {
		if r.layer > 0 {
			r.layer = own[r.layer-1]
		}
		return r
	}
	read := 0
	for _, p := range put {
		for ; read < p.imp.rules; read++ {
			out.Rules = append(out.Rules, ownRule(s.Rules[read]))
		}
		for _, r := range p.sheet.Rules {
			media := make([]int, 0, len(p.imp.media)+len(r.media))
			media = append(media, p.imp.media...)
			for _, m := range r.media {
				media = append(media, p.media+m)
			}
			r.media = media
			if r.in == nil {
				r.in = p.sheet
			}
			switch {
			case r.layer > 0:
				r.layer = p.as[r.layer-1]
			case p.imp.layer > 0:
				r.layer = own[p.imp.layer-1]
			}
			out.Rules = append(out.Rules, r.nestedFrom(p.nests))
		}
		out.faces, out.written.spliced = append(out.faces, facesIn(p.sheet.faces, p.as, placeIn(own, p.imp.layer))...),
			append(out.written.spliced, splice{imp: p.imp, sheet: p.sheet})
	}
	for ; read < len(s.Rules); read++ {
		out.Rules = append(out.Rules, ownRule(s.Rules[read]))
	}
	out.faces, out.palettes, out.Keyframes, out.CounterStyles, out.PositionTries =
		append(out.faces, facesIn(s.faces, own, 0)...), append(out.palettes, s.palettes...),
		append(out.Keyframes, s.Keyframes...), append(out.CounterStyles, s.CounterStyles...),
		append(out.PositionTries, s.PositionTries...)
	return out
}

// beforeImports is the sheet Imported fills: what s says of itself and
// keeps of its text, with none of its rules yet.
func beforeImports(s *Sheet) *Sheet {
	text := sheetText{
		src:    s.written.src,
		rule:   s.written.rule,
		nests:  slices.Clone(s.written.nests),
		joined: s.written.joined,
		within: s.written.within,
		base:   s,
	}

	return &Sheet{
		Name:    s.Name,
		browser: s.browser,
		from:    s.from,
		origin:  s.origin,
		media:   slices.Clone(s.media),
		written: text,
	}
}

// declared is the place from 1 of the layer full in the sheet's list,
// added last when the list has it not.
func (s *Sheet) declared(full string) int {
	if at := slices.Index(s.layers, full); at >= 0 {
		return at + 1
	}
	s.layers = append(s.layers, full)
	return len(s.layers)
}

// declaredUnder is the places from 1 of the layers of the sheet's import
// at place at, named under prefix, the import's own layer: one without a
// name keeps apart from the other imports'.
func (s *Sheet) declaredUnder(prefix string, at int, layers []string) []int {
	unnamed := fmt.Sprint(anonymous, "import", at, "-")

	places := make([]int, len(layers))
	for i, full := range layers {
		name := strings.ReplaceAll(full, anonymous, unnamed)
		places[i] = s.declared(prefix + name)
	}

	return places
}

// importRule reads an @import rule: @import url [layer | layer(name)]
// [supports(condition)] [media query list].
func (p *parser) importRule(t Token) {
	prelude, block := p.prelude()
	switch {
	case block:
		p.warnf(t.Pos, "@import takes no { block }")
		p.skipBlock()
		return
	case p.depth > 0:
		p.warnf(t.Pos, "@import inside a block is ignored, as browsers ignore it")
		return
	case p.begun:
		p.warnf(t.Pos, "@import after other rules is ignored, as browsers ignore it")
		return
	}
	cs := trim(prelude)
	ref, ok := importedSheet(cs)
	if !ok {
		p.warnf(t.Pos, "@import names no sheet")
		return
	}
	rest := trim(cs[1:])
	layer, layered := "", len(rest) > 0 && isFunctionOrWord(rest[0], "layer")
	if layered {
		if !p.browser {
			p.warnf(t.Pos, "@import: layer() is read only as a browser reads a sheet")
			return
		}
		if rest[0].Kind == Function {
			if layer, ok = layerName(trim(rest[0].Args)); !ok {
				p.warnf(t.Pos, "@import: %q is no layer name", strings.TrimSpace(join(rest[0].Args)))
				return
			}
		}
		rest = trim(rest[1:])
	}
	if len(rest) > 0 && rest[0].Kind == Function && strings.EqualFold(rest[0].Text, atSupports) {
		if !p.browser {
			p.warnf(t.Pos, "@import: supports() is read only as a browser reads a sheet")
			return
		}
		if !supportedIn(Component{Token: Token{Kind: LParen}, Args: rest[0].Args}) {
			return
		}
		rest = trim(rest[1:])
	}
	imp := Import{URL: p.origin.Resolve(ref), Pos: t.Pos}
	if layered {
		if layer == "" {
			layer = fmt.Sprint(anonymous, len(p.sheet.layers))
		}
		imp.layer = p.declare(0, layer)
	}
	if len(rest) > 0 {
		queries := mediaParser{browser: p.browser, warn: p.warnf}
		p.sheet.media = append(p.sheet.media, queries.list(rest))
		imp.media = []int{len(p.sheet.media) - 1}
	}
	imp.layers, imp.rules = len(p.sheet.layers), len(p.sheet.Rules)
	p.sheet.written.imports = append(p.sheet.written.imports, imp)
}

// importedSheet is the address an @import's prelude begins with: a url
// or a string.
func importedSheet(cs []Component) (string, bool) {
	if len(cs) == 0 {
		return "", false
	}
	switch c := cs[0]; {
	case c.Kind == URL || c.Kind == String:
		return c.Text, true
	case c.Kind == Function && strings.EqualFold(c.Text, "url"):
		if args := items(c.Args); len(args) == 1 && args[0].Kind == String {
			return args[0].Text, true
		}
	}
	return "", false
}

// isFunctionOrWord reports whether c is the word name, or name( … ).
func isFunctionOrWord(c Component, name string) bool {
	return isWord(c, name) || c.Kind == Function && strings.EqualFold(c.Text, name)
}

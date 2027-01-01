package css

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/rules"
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

// Imports are the sheet s's @import rules a browser follows, in order:
// those written before any rule but @charset and @layer statements,
// whose supports() holds. WithImports puts the sheets they name in their
// places.
func Imports(s *Sheet) []Import { return sourceText(s).imports }

// WithImports is the sheet s with the sheet each of its imports names in
// its place, sheets[i] for Imports(s)[i]: its rules as if they stood
// where the @import is, under its media query list and in its layer,
// its layers named there, inside the import's own. A nil sheet, one not
// there (on its way, failed, a cycle), imports nothing. Each of sheets
// is one whose own imports are already in it.
func WithImports(s *Sheet, sheets []*Sheet) *Sheet {
	out := beforeImports(s)
	kept := sourceText(out)
	own := make([]int, len(s.Layers))
	named := 0
	nameOwn := func(upto int) {
		for ; named < upto; named++ {
			own[named] = layerPlace(out, s.Layers[named])
		}
	}
	var put []placedSheet
	for i, imp := range sourceText(s).imports {
		nameOwn(imp.layers)
		if i >= len(sheets) || sheets[i] == nil { //nolint:gosec // i is checked against sheets first
			continue
		}
		in := sheets[i] //nolint:gosec // i is checked against sheets above
		prefix := ""
		if imp.layer > 0 {
			prefix = s.Layers[imp.layer-1] + "."
		}
		as := layerPlaces(out, prefix, i, in.Layers)
		put = append(put, placedSheet{imp: imp, sheet: in, media: len(out.Media), nests: len(kept.nests), as: as})
		out.Palettes = append(out.Palettes, in.Palettes...)
		out.Keyframes = append(out.Keyframes, keyframesWithin(in.Keyframes, imp.media, len(out.Media))...)
		takeDefinitions(out, in, placement{
			outer:  imp.media,
			base:   len(out.Media),
			layers: as,
			within: placeIn(own, imp.layer),
		})
		kept.nests = append(kept.nests, sourceText(in).nests...)
		out.CounterStyles, out.Media, out.PositionTries = append(out.CounterStyles,
			counterStylesWithin(in.CounterStyles, imp.media, len(out.Media))...), append(out.Media, in.Media...),
			append(out.PositionTries, in.PositionTries...)
	}
	nameOwn(len(s.Layers))
	takeDefinitions(out, s, placement{layers: own})
	ownRule := func(r rules.SheetRule) rules.SheetRule {
		if r.Layer > 0 {
			r.Layer = own[r.Layer-1]
		}
		return r
	}
	read := 0
	for _, p := range put {
		for ; read < p.imp.rules; read++ {
			out.Rules = append(out.Rules, ownRule(s.Rules[read]))
		}
		for _, r := range p.sheet.Rules {
			out.Rules = append(out.Rules, p.rule(r, own))
		}
		out.Faces = append(out.Faces, facesIn(p.sheet.Faces, p.as, placeIn(own, p.imp.layer))...)
		kept.spliced = append(kept.spliced, splice{imp: p.imp, sheet: p.sheet})
	}
	for ; read < len(s.Rules); read++ {
		out.Rules = append(out.Rules, ownRule(s.Rules[read]))
	}
	out.Faces, out.Palettes, out.Keyframes, out.CounterStyles, out.PositionTries =
		append(out.Faces, facesIn(s.Faces, own, 0)...), append(out.Palettes, s.Palettes...),
		append(out.Keyframes, s.Keyframes...), append(out.CounterStyles, s.CounterStyles...),
		append(out.PositionTries, s.PositionTries...)
	return out
}

// placedSheet is a sheet put where the import imp stands in another, whose
// lists hold its media from media on, its nests from nests on, and its
// layers at the places as.
type placedSheet struct {
	imp   Import
	sheet *Sheet
	media int
	nests int
	as    []int
}

// rule is r, a rule of the placed sheet, as one of the sheet it is put in,
// whose layers named beside its imports stand at the places own.
func (p *placedSheet) rule(r rules.SheetRule, own []int) rules.SheetRule {
	media := make([]int, 0, len(p.imp.media)+len(r.Media))
	media = append(media, p.imp.media...)
	for _, m := range r.Media {
		media = append(media, p.media+m)
	}
	r.Media = media

	if r.In == nil {
		r.In = p.sheet
	}

	switch {
	case r.Layer > 0:
		r.Layer = p.as[r.Layer-1]
	case p.imp.layer > 0:
		r.Layer = own[p.imp.layer-1]
	}

	return nestedFrom(r, p.nests)
}

// beforeImports is the sheet WithImports fills: what s says of itself and
// keeps of its text, with none of its rules yet.
func beforeImports(s *Sheet) *Sheet {
	kept := sourceText(s)
	text := sheetText{
		src:    kept.src,
		rule:   kept.rule,
		nests:  slices.Clone(kept.nests),
		joined: kept.joined,
		within: kept.within,
		base:   s,
	}

	return &Sheet{
		Name:      s.Name,
		AsBrowser: s.AsBrowser,
		Address:   s.Address,
		Origin:    s.Origin,
		Media:     slices.Clone(s.Media),
		Source:    &text,
	}
}

// layerPlace is the place from 1 of the layer full in the sheet's list,
// added last when the list has it not.
func layerPlace(s *Sheet, full string) int {
	if at := slices.Index(s.Layers, full); at >= 0 {
		return at + 1
	}
	s.Layers = append(s.Layers, full)
	return len(s.Layers)
}

// layerPlaces is the places from 1 of the layers of the sheet's import
// at place at, named under prefix, the import's own layer: one without a
// name keeps apart from the other imports'.
func layerPlaces(s *Sheet, prefix string, at int, layers []string) []int {
	unnamed := fmt.Sprint(anonymous, "import", at, "-")

	places := make([]int, len(layers))
	for i, full := range layers {
		name := strings.ReplaceAll(full, anonymous, unnamed)
		places[i] = layerPlace(s, prefix+name)
	}

	return places
}

// misplacesImport reports, and says, that the @import at t stands where a sheet has none.
func (p *parser) misplacesImport(t Token) bool {
	switch {
	case p.depth > 0:
		p.warnf(t.Pos, "@import inside a block is ignored, as browsers ignore it")
	case p.begun || p.named:
		p.warnf(t.Pos, "@import after other rules is ignored, as browsers ignore it")
		p.refuse()
	default:
		return false
	}

	return true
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
	case p.misplacesImport(t):
		return
	}
	cs := trim(prelude)
	if p.refusesImport(cs) {
		return
	}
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
		if !p.names.supportedIn(Component{Token: Token{Kind: LParen}, Args: rest[0].Args}) {
			return
		}
		rest = trim(rest[1:])
	}
	imp := Import{URL: p.origin.Resolve(ref), Pos: t.Pos}
	if layered {
		if layer == "" {
			layer = fmt.Sprint(anonymous, len(p.sheet.Layers))
		}
		imp.layer = p.declare(0, layer)
	}
	if len(rest) > 0 {
		queries := mediaParser{browser: p.browser, warn: p.warnf}
		p.sheet.Media = append(p.sheet.Media, queries.list(rest))
		imp.media = []int{len(p.sheet.Media) - 1}
	}
	imp.layers, imp.rules = len(p.sheet.Layers), len(p.sheet.Rules)
	text := sourceText(p.sheet)
	text.imports = append(text.imports, imp)
	p.sheet.Importing = true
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

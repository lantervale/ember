// Package fonts holds a Document's font families: it measures text for
// layout from the font files' own units, and gives export the same files
// for Chrome.
package fonts

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/lantervale/ember/internal/colourfont"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/fontfile"
	"github.com/lantervale/ember/internal/shape"
	"github.com/lantervale/ember/ui/internal/box"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Face is one font file of a family.
type Face struct {
	Family string
	Weight int
	// WeightMax is the heaviest weight a variable font's face covers, 0
	// or Weight for one weight.
	WeightMax int
	Italic    bool
	// Stretch is the width the face is of, as a percentage of the normal
	// one, to StretchMax for a variable font's; 0 for 100.
	Stretch, StretchMax float32
	// AutoWeight and AutoStretch are a face of an @font-face that gives
	// no weight or width: normal, or a variable font's own.
	AutoWeight, AutoStretch bool
	// Display is how the face of the web shows while its file is on its
	// way, period where it is in it, and expired whether it is past its
	// swap period without its file.
	Display Display
	period  period
	expired bool
	// Ranges are the characters the face draws, all without any.
	Ranges []Range
	// Look is how its @font-face has the face measured and drawn.
	Look Look
	// TTF is the face's file, nil while it is on its way (web).
	TTF  []byte
	font *fontfile.Font
	upem float32
	// ascii is 1 once the face is known to draw every printable ASCII
	// character, -1 once known not to.
	ascii int8
	// colour is 1 once the face is known to have glyphs in colour, -1 once known not to.
	colour int8
	// apples is 1 once the face is known to be Apple Color Emoji, -1 once known not to.
	apples int8
	// shaper is the face's layout tables, read when it is first shaped;
	// han what text-spacing-trim reads of its glyphs, by character, and
	// pairs what its chws does to two side by side.
	shaper *shape.Font
	han    map[hanKey]hanGlyph
	pairs  map[[2]rune]hanPair
	// vertical is the face's vertical metrics, read when it first sets a
	// character upright in a vertical line.
	vertical *vertical
	// web is the file of an @font-face's face that is fetched.
	web *File
	// file is the installed font the face is read from when it is first
	// drawn with, nil for a face added with its bytes.
	file *installedFace
	// typo is OS/2's typographic ascender and descender, read once
	// (typoRead), typoOK when the face has them.
	typo             [2]float32
	typoRead, typoOK bool
}

// Of is a ui.Document's set, for export.
var Of func(doc any) *Set //nolint:gochecknoglobals // a hook ui sets, as Of in assets

// Set is the families a Document knows.
type Set struct {
	// emoji reports the grapheme clusters drawn as emoji pictures.
	emoji func(cluster string) bool
	faces []*Face
	// picked is the face plainFace chose for each font, by its key, until the faces
	// change (forget).
	picked map[chainKey]*Face
	// behind are the families namedBehind found for each list, until the same.
	behind     map[chainKey]*familyList
	lastBehind lastBehind
	// lists are the familyLists in use, by their names, kept as long as the set.
	lists map[string]*familyList
	buf   sfnt.Buffer
	// shapedRuns are the widths of runs shaped so far; run and key are
	// the glyphs of the run being measured.
	shapedRuns shapedRuns
	run        []shape.Glyph
	key        []byte
	// scratch is the copy of the run ShapeIn works on, which the shaped runs' glyphs
	// read nothing of once measured.
	scratch []shape.Glyph
	// counted counts the glyphs measures count, each its own part's (Carets).
	counted int
	// tallies, set, take the advance of each cluster of the text measured.
	tallies *tallies
	// advances are the texts measured lately, kept across layouts.
	advances advances
	// uprights are the clusters set upright in vertical lines so far.
	uprights map[uprightKey]uprightSet
	// scale is device pixels per point, 0 for 1, and scaled whether a text measured so far takes room by it:
	// one with Apple's emoji.
	scale  float32
	scaled bool
	installing
	webFonts
	fallback systemFallback
	generics Generics
}

// SetScale sets the device pixels per point the text is drawn at, which
// metrics round to, as Chrome rounds them to device pixels.
func (s *Set) SetScale(pixels float32) {
	if s.scaled && s.scale != pixels {
		s.advances.forget()
	}
	s.scale = pixels
}

// Pixels is where the set has its Scale, for the faces its text is drawn with to follow it.
func (s *Set) Pixels() *float32 { return &s.scale }

// em is the em that c's advances are of in text of size, scaled by its size-adjust: size, but for Apple's emoji.
func (s *Set) em(c *Face, size float32) float32 {
	size *= c.Look.adjust()
	if !c.isApples() {
		return size
	}
	s.scaled = true

	return colourfont.ApplesEm(size, s.scale)
}

// Scale is the device pixels per point SetScale set, 0 before it.
func (s *Set) Scale() float32 { return s.scale }

// goMono is the monospace family Builtin adds and Fallback draws with.
const goMono = "Go Mono"

// Builtin is "Go" (regular, bold, italic, bold italic) and "Go Mono".
func Builtin() *Set {
	s := &Set{}
	for _, f := range []struct {
		family string
		weight int
		italic bool
		ttf    []byte
	}{
		{"Go", 400, false, goregular.TTF},
		{"Go", 700, false, gobold.TTF},
		{"Go", 400, true, goitalic.TTF},
		{"Go", 700, true, gobolditalic.TTF},
		{goMono, 400, false, draw.MonoTTF()},
	} {
		if err := s.Add(f.family, f.weight, f.italic, f.ttf); err != nil {
			panic(err)
		}
	}
	return s
}

// Add parses a font file into family.
func (s *Set) Add(family string, weight int, italic bool, ttf []byte) error {
	f, err := fontfile.Parse(ttf)
	if err != nil {
		return err
	}
	s.faces = append(s.faces,
		&Face{Family: family, Weight: weight, Italic: italic, TTF: ttf, font: f, upem: float32(f.UnitsPerEm())})
	s.forget()
	return nil
}

// Faces is every face, in the order added; of the installed ones, those
// drawn with so far.
func (s *Set) Faces() []*Face {
	if s.installed == nil && len(s.web) == 0 {
		return s.faces
	}
	var read []*Face
	for _, c := range s.faces {
		if c.font != nil {
			read = append(read, c)
		}
	}
	for _, c := range s.web {
		if c.font != nil {
			read = append(read, c)
		}
	}
	return read
}

// The generic families a program can give faces of its own.
const (
	genericSerif  = "serif"
	genericSans   = "sans-serif"
	genericSystem = "system-ui"
	genericMono   = "monospace"
)

// generic are the generic families and the faces drawing them.
//
//nolint:gochecknoglobals // a lookup table
var generic = [...]struct{ name, face string }{
	{genericSans, "Go"}, {genericSerif, "Go"}, {genericSystem, "Go"}, {genericMono, goMono},
}

// Generics are the families a program draws the generic families with,
// and Initial those it draws font-family's initial value and a list of
// no family the set has with, the first the set has winning; none leaves
// the engine's face.
type Generics struct {
	Serif, SansSerif, Monospace, Initial []string
}

// own are the families the program gave the generic family name.
func (g Generics) own(name string) []string {
	switch name {
	case genericSerif:
		return g.Serif
	case genericSans:
		return g.SansSerif
	case genericMono:
		return g.Monospace
	}
	return nil
}

// SetGenerics has the set draw the generic families and the initial one
// with g's families, where it has them.
func (s *Set) SetGenerics(g Generics) {
	s.generics = g
	s.forget()
}

// genericFace is the family drawing name when it is a generic family, in
// any case, without allocating: Face runs for every text run every frame.
// It is the first of the program's families the set has, else the
// engine's.
func (s *Set) genericFace(name string) (string, bool) {
	for _, g := range generic {
		if !strings.EqualFold(name, g.name) {
			continue
		}
		if found := s.first(s.generics.own(g.name)); found != "" {
			return found, true
		}
		return g.face, true
	}
	return "", false
}

// initialFamily is the family drawing a list of no family the set has.
func (s *Set) initialFamily() string {
	if found := s.first(s.generics.Initial); found != "" {
		return found
	}
	return "Go"
}

// first is the first of families the set has, "" for none.
func (s *Set) first(families []string) string {
	for _, family := range families {
		if found := s.found(family); found != "" {
			return found
		}
	}
	return ""
}

// found is the family of the set, or of the machine once SetInstalled
// says what it holds, that name names; "" for none.
func (s *Set) found(name string) string {
	if s.has(name) {
		return name
	}
	if s.installed != nil {
		return s.installedFamily(name)
	}
	return ""
}

// Face is the face drawing f: the first family of its list the set has,
// or the machine has once SetInstalled says what it holds, else Go, then
// the closest weight in the asked style.
func (s *Set) Face(f computed.Font) *Face {
	if ch := s.chained(f); ch != nil {
		return ch.first()
	}
	return s.plainFace(f)
}

// plainFace is Face without the faces of the web: picked once for each font, until the
// faces change.
func (s *Set) plainFace(f computed.Font) *Face {
	key := keyOf(f)
	if c, ok := s.picked[key]; ok {
		return c
	}

	c := s.pickRead(f)
	if s.picked == nil {
		s.picked = map[chainKey]*Face{}
	}
	s.picked[key] = c

	return c
}

// pickRead is the face pick chooses for f, its file read: a face whose file fails to
// read leaves the set, and the next is chosen.
func (s *Set) pickRead(f computed.Font) *Face {
	for {
		c := s.pick(f)
		if c == nil || c.font != nil || s.read(c) {
			return c
		}
	}
}

// forget drops what the set kept of its faces, which changed: the advances measured
// and the faces picked.
func (s *Set) forget() {
	s.advances.forget()
	clear(s.picked)
	clear(s.behind)
	s.lastBehind = lastBehind{}
}

func (s *Set) pick(f computed.Font) *Face {
	family := s.initialFamily()
	for _, entry := range f.Family {
		if found := s.familyOf(entry); found != "" {
			family = found
			break
		}
	}
	var best *Face
	score := func(c *Face) int {
		d := c.Weight - int(f.Weight)
		if d < 0 {
			d = -d
		}
		if c.Italic != f.Italic {
			d += 10000
		}
		return d
	}
	for _, c := range s.faces {
		if c.Family == family && (best == nil || score(c) < score(best)) {
			best = c
		}
	}
	return best
}

// familyOf is the family drawing entry of a font-family list, "" when
// the set has none.
func (s *Set) familyOf(entry string) string {
	name, quoted := computed.FamilyName(entry)
	if g, ok := s.genericFace(name); ok && !quoted {
		return s.found(g)
	}
	if !computed.NamesFamily(entry) {
		return ""
	}
	return s.found(name)
}

func (s *Set) has(family string) bool {
	for _, c := range s.faces {
		if c.Family == family {
			return true
		}
	}
	return false
}

// Metrics are the face's hhea metrics at f.Size, ascent, descent and
// line gap each rounded to whole device pixels as Chrome rounds them.
func (s *Set) Metrics(f computed.Font) box.Metrics { return s.metricsOf(s.Face(f), f.Size) }

// metricsOf are c's metrics at size: its own, or those its @font-face
// gives in their place, scaled by its size-adjust.
func (s *Set) metricsOf(c *Face, size float32) box.Metrics {
	m, err := c.font.Metrics(&s.buf, fixed.I(int(c.upem)), font.HintingNone)
	if err != nil {
		return box.Metrics{}
	}
	size *= c.Look.adjust()
	px := s.scale
	if px <= 0 {
		px = 1
	}
	if c.isApples() {
		size = colourfont.ApplesPixels(size*px) / px
	}
	scale := size / c.upem
	ascent := float32(m.Ascent) / 64 * scale
	descent := float32(m.Descent) / 64 * scale
	gap := float32(m.Height)/64*scale - ascent - descent
	ascent = c.Look.Ascent.or(ascent, size)
	descent = c.Look.Descent.or(descent, size)
	gap = c.Look.LineGap.or(gap, size)
	ascent, descent = round(ascent*px), round(descent*px)
	if appleAscent && c.file != nil && slices.Contains(widenedAscent[:], c.Family) {
		ascent += float32(math.Floor(float64((ascent+descent)*0.15 + 0.5)))
	}
	out := box.Metrics{Ascent: ascent / px, Descent: descent / px, LineGap: round(max(gap, 0)*px) / px,
		XHeight: float32(m.XHeight) / 64 * scale, CapHeight: float32(m.CapHeight) / 64 * scale}
	c.underlined(&out, scale)
	return out
}

// Has reports whether f's own face has a glyph for r.
func (s *Set) Has(f computed.Font, r rune) bool { return s.hasGlyph(s.Face(f), r) }

func round(v float32) float32 { return float32(int(v + 0.5)) }

// appleAscent is whether the machine's Times, Helvetica and Courier
// stand taller than their files say, as Chrome on macOS has them
// (FontMetrics::AscentDescentWithHacks, after Safari): 15% of their
// height, in whole device pixels, added to their ascent.
//
//nolint:gochecknoglobals // the platform's, set apart by tests
var appleAscent = runtime.GOOS == goosDarwin

// goosDarwin is macOS's GOOS.
const (
	goosDarwin  = "darwin"
	goosWindows = "windows"
)

//nolint:gochecknoglobals // a lookup table
var widenedAscent = [...]string{times, helvetica, "Courier"}

// Advance is the width of text in f, kerning included; a character f's
// face lacks takes the Fallback face's advance.
func (s *Set) Advance(f computed.Font, text string) float32 { return s.AdvanceIn(f, text, "", "") }

// AdvanceIn is Advance for text between before and after, which shape
// it where its letters join with theirs (box.ContextFonts).
func (s *Set) AdvanceIn(f computed.Font, text, before, after string) float32 {
	return s.advanceIn(f, text, before, after, all)
}

// AdvanceAmid is the advance of text's own glyphs, text shaped as one
// with lead before it and trail after it, between before and after
// (box.WholeFonts): a glyph is text's where its cluster starts in it.
func (s *Set) AdvanceAmid(f computed.Font, text, lead, trail, before, after string) float32 {
	if lead == "" && trail == "" {
		return s.AdvanceIn(f, text, before, after)
	}
	if f.Caps != computed.NormalCaps {
		drawn := s.Caps(f, lead+text+trail)
		if runs := drawn.SmallCaps(text); runs != nil {
			return s.capitalsAmid(drawn, runs, lead, trail)
		}
	}
	return s.advanceAmid(f, text, lead, trail, before, after)
}

// advanceAmid is advanceIn for text's own glyphs with lead and trail shaped round it,
// keyed by the three apart, so that a text measured lately costs no joining of them.
func (s *Set) advanceAmid(f computed.Font, text, lead, trail, before, after string) float32 {
	if !shape.JoinsAcross(before, after) {
		before, after = "", ""
	}
	key := s.advances.keyOf(f, text, before, after, all)
	key.lead, key.trail = lead, trail
	if m, ok := s.advances.get(key); ok {
		s.counted += int(m.counted)
		return m.width
	}

	counted := s.counted
	w := s.measureIn(f, lead+text+trail, before, after, part{len(lead), len(lead) + len(text)})
	glyphs := int32(s.counted - counted) //nolint:gosec // the glyphs of a text
	s.advances.put(key, measured{width: w, counted: glyphs})

	return w
}

// advanceIn is the advance of the glyphs own has of text between before
// and after.
func (s *Set) advanceIn(f computed.Font, text, before, after string, own part) float32 {
	if !shape.JoinsAcross(before, after) {
		before, after = "", ""
	}
	key := s.advances.keyOf(f, text, before, after, own)
	if m, ok := s.advances.get(key); ok {
		s.counted += int(m.counted)
		return m.width
	}

	counted := s.counted
	w := s.measureIn(f, text, before, after, own)
	glyphs := int32(s.counted - counted) //nolint:gosec // the glyphs of a text
	s.advances.put(key, measured{width: w, counted: glyphs})

	return w
}

// measureIn shapes text between before and after and sums the advances
// of the glyphs own has: advanceIn, when the text was not measured lately.
func (s *Set) measureIn(f computed.Font, text, before, after string, own part) float32 {
	f = s.Caps(f, text)
	if runs := f.SmallCaps(text); runs != nil {
		var w float32
		for _, r := range runs {
			w += s.Advance(r.Font, r.Text)
		}
		return w
	}
	if (s.emoji == nil || isASCII(text)) && !PresentationOf(f).MayAskForEmoji(text) {
		return s.advance(f, text, before, after, own)
	}
	var w float32
	start := 0
	rest, state := text, -1
	var c string
	for at := 0; len(rest) > 0; {
		c, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		if width, ok := s.pictureAdvance(f, c); ok {
			w += s.advance(f, text[start:at], before+text[:start], text[at:]+after, own.in(start))
			s.measuring(0)
			if own.has(at) {
				w += width
				s.tallyPoints(at, width)
			}
			start = at + len(c)
			s.measuring(start)
		}
		at += len(c)
	}
	w += s.advance(f, text[start:], before+text[:start], after, own.in(start))
	s.measuring(0)

	return w
}

// SetEmoji has Advance measure each grapheme cluster has reports, and
// twod draws as an emoji picture, one em wide, as twod does.
func (s *Set) SetEmoji(has func(cluster string) bool) {
	s.emoji = has
	s.forget()
}

// drawsASCII reports whether c draws every printable ASCII character
// itself, so that no ASCII text needs a fallback.
func (s *Set) drawsASCII(c *Face) bool {
	if c.ascii == 0 && c.font != nil {
		c.ascii = 1
		for r := rune(0x21); r < 0x7f; r++ {
			if !c.covers(r) || !s.hasGlyph(c, r) {
				c.ascii = -1
				break
			}
		}
	}
	return c.ascii > 0
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// fallbackAdvance is r's advance at size in the fallback face, when c lacks r and the
// fallback draws it.
func (s *Set) fallbackAdvance(c *Face, r rune, size float32) (float32, bool) {
	fb := s.Fallback()
	if fb == nil || fb == c {
		return 0, false
	}
	g, err := fb.font.GlyphIndex(&s.buf, r)
	if err != nil || g == 0 {
		return 0, false
	}
	a, err := fb.font.GlyphAdvance(&s.buf, g, fixed.I(int(fb.upem)), font.HintingNone)
	if err != nil {
		return 0, true
	}
	return float32(a) / 64 * size / fb.upem, true
}

// spaceAdvance is the advance of a space character c lacks at size, as
// draw.SpaceAdvance has Chrome draw it in c.
func (s *Set) spaceAdvance(c *Face, r rune, size float32) (float32, bool) {
	size *= c.Look.adjust()
	return draw.SpaceAdvance(r, size, func(r rune) (float32, bool) {
		g, err := c.font.GlyphIndex(&s.buf, r)
		if err != nil || g == 0 {
			return 0, false
		}
		a, err := c.font.GlyphAdvance(&s.buf, g, fixed.I(int(c.upem)), font.HintingNone)
		if err != nil {
			return 0, false
		}
		return float32(a) / 64 * size / c.upem, true
	})
}

// advance is the width of the glyphs own has of text in f's face, shaped
// with f's features between before and after, the fallback's characters
// in it, and those the machine's faces draw in runs of each.
func (s *Set) advance(f computed.Font, text, before, after string, own part) float32 {
	if ch := s.chained(f); ch != nil {
		return s.chainAdvance(ch, f, text, before, after, own)
	}
	c := s.Face(f)
	script := shape.Script(text)
	var w float32
	var other float32
	run := s.run[:0]
	// sys is the installed face the run is of, nil for c.
	var sys *Face
	flush := func() {
		if sys == nil {
			w += s.shaped(c, script, f, run, nil, around(text, run, before, after), own)
			s.tallyRun(s.em(c, f.Size), c.upem)
		} else if len(run) > 0 {
			other += s.shaped(sys, script, f, run, nil, around(text, run, before, after), own) * s.em(sys, f.Size) / sys.upem
			s.tallyRun(s.em(sys, f.Size), sys.upem)
		}
		run, sys = run[:0], nil
	}
	for i, r := range text {
		if sc, ok := shape.ScriptOf(r); ok && sc != script {
			flush()
			script = sc
		}
		g, err := c.font.GlyphIndex(&s.buf, r)
		if err != nil {
			continue
		}
		if sys != nil && joins(r) {
			g, _ = sys.font.GlyphIndex(&s.buf, r)
			//nolint:gosec // a glyph index and a text offset
			run = append(run, shape.Glyph{ID: uint16(g), Cluster: int32(i), Char: r})
			continue
		}
		var fc *Face
		var a float32
		apart := false
		if g == 0 {
			fc, g, a, apart = s.missing(f, c, r)
		}
		if fc != nil {
			if fc != sys {
				flush()
				sys = fc
			}
			//nolint:gosec // a glyph index and a text offset
			run = append(run, shape.Glyph{ID: uint16(g), Cluster: int32(i), Char: r})
			continue
		}
		if apart {
			if own.has(i) {
				other += a
				s.tallyPoints(i, a)
			}
			flush()
			continue
		}
		if sys != nil {
			flush()
		}
		//nolint:gosec // a glyph index and a text offset
		run = append(run, shape.Glyph{ID: uint16(g), Cluster: int32(i), Char: r})
	}
	flush()
	s.run = run
	return w*s.em(c, f.Size)/c.upem + other
}

// missing is how r, which c, f's face, lacks, is measured: its advance in
// the Fallback face, else the machine's face drawing it and its glyph
// there (before it, for SetMachineFirst), else the advance of a space c lacks; ok false and no face for
// none, drawn as c's missing glyph.
func (s *Set) missing(f computed.Font, c *Face, r rune) (*Face, sfnt.GlyphIndex, float32, bool) {
	if fc, fg := s.beforeFallback(f, r); fc != nil {
		return fc, fg, 0, false
	}
	if a, ok := s.fallbackAdvance(c, r, f.Size); ok {
		return nil, 0, a, true
	}
	if fc, fg := s.systemGlyph(f, r); fc != nil {
		return fc, fg, 0, false
	}
	a, ok := s.spaceAdvance(c, r, f.Size)
	return nil, 0, a, ok
}

// joins reports whether r is shaped with the character before it,
// whichever face draws that: a joiner or a variation selector.
func joins(r rune) bool { return r == 0x200C || r == 0x200D || shape.VariationSelector(r) }

// Fallback is the face that draws what a face lacks: Go Mono, whose
// arrows, triangles and ticks Go has not.
func (s *Set) Fallback() *Face {
	for _, c := range s.faces {
		if c.Family == goMono {
			return c
		}
	}
	return nil
}

// FallbackRanges are the characters c lacks that the Fallback face has,
// below U+3000, as a CSS unicode-range; "" for none, and where the machine's
// faces come first, which a browser finds by itself.
func (s *Set) FallbackRanges(c *Face) string {
	fb := s.Fallback()
	if fb == nil || fb == c || c.web != nil || s.MachineFirst() {
		return ""
	}
	var ranges []string
	start := rune(-1)
	flush := func(end rune) {
		if start < 0 {
			return
		}
		if start == end {
			ranges = append(ranges, fmt.Sprintf("U+%X", start))
		} else {
			ranges = append(ranges, fmt.Sprintf("U+%X-%X", start, end))
		}
		start = -1
	}
	for r := rune(0x20); r < 0x3000; r++ {
		g, _ := c.font.GlyphIndex(&s.buf, r)
		fg, _ := fb.font.GlyphIndex(&s.buf, r)
		if g == 0 && fg != 0 {
			if start < 0 {
				start = r
			}
			continue
		}
		flush(r - 1)
	}
	flush(0x2FFF)
	return strings.Join(ranges, ", ")
}

// FallbackMetrics are the largest metrics of the faces besides f's own
// that draw some of text, the Fallback's and the machine's, as
// box.FallbackFonts says.
func (s *Set) FallbackMetrics(f computed.Font, text string) (box.Metrics, bool) {
	if ch := s.chained(f); ch != nil {
		return s.chainFallbackMetrics(ch, f.Size, text)
	}
	c, fb := s.Face(f), s.Fallback()
	if fb == c {
		fb = nil
	}
	asks := PresentationOf(f).MayAskForEmoji(text)
	if fb == nil && !s.fallback.on || !asks && isASCII(text) && s.drawsASCII(c) {
		return box.Metrics{}, false
	}
	var out box.Metrics
	found := false
	var seen *Face
	add := func(m box.Metrics) {
		if !found {
			out, found = m, true
			return
		}
		out.Ascent, out.Descent = max(out.Ascent, m.Ascent), max(out.Descent, m.Descent)
		out.LineGap = max(out.LineGap, m.LineGap)
	}
	for i, r := range text {
		if asks {
			if emoji, _ := s.asked(f, text, i, r); emoji != nil && emoji != seen {
				add(s.metricsOf(emoji, f.Size))
				seen = emoji
				continue
			}
		}
		if g, _ := c.font.GlyphIndex(&s.buf, r); g != 0 {
			continue
		}
		if sc, _ := s.beforeFallback(f, r); sc != nil {
			if sc != seen {
				add(s.metricsOf(sc, f.Size))
				seen = sc
			}
			continue
		}
		if fb != nil {
			if g, _ := fb.font.GlyphIndex(&s.buf, r); g != 0 {
				if seen != fb {
					add(s.Metrics(computed.Font{Family: []string{fb.Family}, Size: f.Size, Weight: float32(fb.Weight)}))
					seen = fb
				}
				continue
			}
		}
		if sc, _ := s.systemGlyph(f, r); sc != nil && sc != seen {
			add(s.metricsOf(sc, f.Size))
			seen = sc
		}
	}
	return out, found
}

var _ box.FallbackFonts = (*Set)(nil)

// Draws reports whether text shows whole in f, as twod's Face.Draws
// says: each grapheme cluster an emoji picture, or, when it is a single
// character (a variation selector aside), a glyph of f's face or of the
// fallback. A keycap, a toned emoji or a flag needs its picture.
func (s *Set) Draws(f computed.Font, text string) bool {
	if ch := s.chained(f); ch != nil {
		return s.chainDraws(ch, text)
	}
	c, fb := s.Face(f), s.Fallback()
	rest, state := text, -1
	var g string
	for len(rest) > 0 {
		g, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		if s.ownPicture(g) {
			continue
		}
		bare := presentation.Replace(g)
		if utf8.RuneCountInString(bare) != 1 {
			return false
		}
		r, _ := utf8.DecodeRuneInString(bare)
		if !s.hasGlyph(c, r) && (fb == nil || !s.hasGlyph(fb, r)) {
			if sc, _ := s.systemGlyph(f, r); sc == nil {
				return false
			}
		}
	}
	return true
}

func (s *Set) hasGlyph(c *Face, r rune) bool {
	g, err := c.font.GlyphIndex(&s.buf, r)
	return err == nil && g != 0
}

// presentation removes the selectors of text and emoji presentation
// (VS15, VS16), which a single character's glyph draws with it.
var presentation = strings.NewReplacer("\ufe0f", "", "\ufe0e", "") //nolint:gochecknoglobals // a Replacer built once

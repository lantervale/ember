package fonts

import (
	"iter"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/shape"
)

// systemFallback is a Set's drawing of the characters no face of a font
// has with the machine's fonts, as Chrome asks the platform for a font
// that has them: off until SetSystemFallback.
type systemFallback struct {
	on bool
	// first is whether it comes before the Fallback (SetMachineFirst).
	first bool
	// chosen is the face drawing each character in each context, nil
	// where the machine has none.
	chosen map[fallbackKey]*Face
	// asked is the font of emoji for each character that a selector or a tone made one.
	asked map[fallbackKey]*Face
	// read are the installed fonts parsed for it, nil for one that
	// can't be drawn with.
	read map[*installedFace]*Face
	// drawn are the faces chosen in each context, in the order chosen,
	// with the characters each draws there.
	drawn map[fallbackContext]*fallbackFaces
	// gen counts the characters chosen so far.
	gen uint64
	// waiting are what characters wait for off the frame, each closed once it is there: the coverage of
	// every installed font, and the order of the system's library for a language.
	waiting map[<-chan struct{}]bool
	// wake has what shows the text look again once something it waits for is there, nil for nothing.
	wake func()
}

type fallbackFaces struct {
	faces []*Face
	runes map[*Face][]rune
}

// fallbackContext is what Chrome asks the platform for a font by,
// besides the character: the language of the text, the generic family
// its font list stands on, and its weight and style.
type fallbackContext struct {
	locale       locale
	class        fallbackClass
	bold, italic bool
	// emoji is how the text has the signs that may be emoji.
	emoji computed.FontEmoji
	// lang is the language of the text as it is written, where the system's library sorts the fonts by it.
	lang string
	// behind are the machine's families that the font list names behind the one text is drawn
	// with, nil for none: one list for all that name the same, so it is compared as a number is.
	behind *familyList
}

// familyList is a list of the machine's families, held once by a Set (listOf).
type familyList struct{ names []string }

// all are its names, none for nil.
func (l *familyList) all() []string {
	if l == nil {
		return nil
	}

	return l.names
}

// weight is the weight a face of a family the platform names for no
// weight of its own is picked closest to.
func (cx fallbackContext) weight() int {
	if cx.bold {
		return 700
	}
	return 400
}

type fallbackKey struct {
	r  rune
	cx fallbackContext
}

// locale is what of a language picks the faces of Han characters and
// the punctuation Chinese, Japanese and Korean share.
type locale uint8

const (
	localeNone locale = iota
	localeJa
	localeKo
	localeZhHans
	localeZhHant
	// Those from here on have fonts of their own in Chrome on Windows alone (windowsLocale).
	localeArabic
	localeUrdu
	localeDevanagari
	localeCyrillic
)

// localeOf is lang's locale, as Chrome reads a BCP 47 tag: Chinese
// written in Taiwan, Hong Kong or Macao, or said to be Traditional, is
// Traditional, other Chinese Simplified.
func localeOf(lang string) locale {
	if localesOfWindows {
		if loc, known := windowsLocale(lang); known {
			return loc
		}
	}
	language, rest := cutTag(lang)
	switch {
	case strings.EqualFold(language, "ja"):
		return localeJa
	case strings.EqualFold(language, "ko"):
		return localeKo
	case strings.EqualFold(language, "yue"):
		return localeZhHant
	case strings.EqualFold(language, "zh"):
		return chineseLocale(rest)
	}
	return localeNone
}

// chineseLocale is the locale of Chinese as the parts of its tag after the language say:
// the first of them that names a script or a place.
func chineseLocale(parts string) locale {
	for parts != "" {
		var part string
		part, parts = cutTag(parts)
		named := func(tag string) bool { return strings.EqualFold(part, tag) }

		switch {
		case named("hant"), named("tw"), named("hk"), named("mo"):
			return localeZhHant
		case named("hans"), named("cn"), named("sg"):
			return localeZhHans
		}
	}
	return localeZhHans
}

// cutTag is the first part of a language tag, and the parts after it.
func cutTag(tag string) (string, string) {
	end := strings.IndexAny(tag, "-_")
	if end < 0 {
		return tag, ""
	}
	return tag[:end], tag[end+1:]
}

// fallbackClass is the kind of face the font list stands on, which Chrome's
// fallback follows: a serif font falls back to serif faces.
type fallbackClass uint8

const (
	classSans fallbackClass = iota
	classSerif
	classMono
	// classNamedSerif is a serif family by its own name, as Times, without the generic one
	// behind it: macOS keeps to serif faces where the language names no face of its own.
	classNamedSerif
	// classNamedSerifBeforeSerif is one with the generic serif behind it: all are serif faces.
	classNamedSerifBeforeSerif
	// classSansBeforeSerif is a family that is no serif, the generic serif behind it: the
	// faces a language names are serif ones, and the others not.
	classSansBeforeSerif
	// classNamedAlone is a family with no generic one behind it, which Windows alone tells apart.
	classNamedAlone
)

// SetSystemFallback has the set draw a character that no face of a font
// has, nor the Fallback, with an installed face that has it, chosen as
// Chrome on the machine's platform chooses it: once SetInstalled or Land
// gives it the machine's fonts.
func (s *Set) SetSystemFallback(on bool) {
	s.fallback.on = on
	s.forget()
}

// SetMachineFirst has the machine's faces draw what no face of a font has before the Fallback does,
// which is left what the machine lacks: for a browser's page, whose signs are then the machine's.
func (s *Set) SetMachineFirst(first bool) {
	s.fallback.first = first
	s.forget()
}

// MachineFirst reports whether SetMachineFirst turned it on, with the system fallback.
func (s *Set) MachineFirst() bool { return s.fallback.on && s.fallback.first }

// beforeFallback is systemGlyph where the machine's faces come before the Fallback, nil where they
// come after it.
func (s *Set) beforeFallback(f computed.Font, r rune) (*Face, sfnt.GlyphIndex) {
	if !s.MachineFirst() {
		return nil, 0
	}

	return s.systemGlyph(f, r)
}

// SystemFallback reports whether SetSystemFallback turned it on.
func (s *Set) SystemFallback() bool { return s.fallback.on }

// FallbackContext is what picks the machine's faces drawing what a font
// lacks, besides the character: equal for two fonts that fall back to the
// same faces, zero without the system fallback.
type FallbackContext = fallbackContext

// FallbackContext is f's.
func (s *Set) FallbackContext(f computed.Font) FallbackContext {
	if !s.fallback.on || s.installed == nil {
		return FallbackContext{}
	}
	return s.contextOf(f)
}

// SystemGen counts the characters the machine's faces were chosen for
// so far: what draws text changes with it.
func (s *Set) SystemGen() uint64 { return s.fallback.gen }

// FallbackFace is an installed face drawing what a font lacks, and the
// characters it draws for it.
type FallbackFace struct {
	Face   *Face
	Ranges []Range
}

// SystemFaces are the installed faces drawing what f lacks, in the
// order they were first chosen, each with the characters it draws in
// f's context so far: what layout measured them in.
func (s *Set) SystemFaces(f computed.Font) []FallbackFace {
	if !s.fallback.on || s.installed == nil {
		return nil
	}
	d := s.fallback.drawn[s.contextOf(f)]
	if d == nil {
		return nil
	}
	out := make([]FallbackFace, 0, len(d.faces))
	for _, c := range d.faces {
		out = append(out, FallbackFace{Face: c, Ranges: rangesOf(d.runes[c])})
	}
	return out
}

func rangesOf(runes []rune) []Range {
	sorted := slices.Clone(runes)
	slices.Sort(sorted)
	var out []Range
	for _, r := range sorted {
		if k := len(out) - 1; k >= 0 && r <= out[k].Hi+1 {
			out[k].Hi = max(out[k].Hi, r)
			continue
		}
		out = append(out, Range{Lo: r, Hi: r})
	}
	return out
}

// contextOf is f's fallback context.
func (s *Set) contextOf(f computed.Font) fallbackContext {
	return fallbackContext{
		locale: localeOf(f.Lang),
		lang:   s.installed.languageOf(f),
		class:  s.classOf(f.Family),
		bold:   f.Weight >= 600,
		italic: f.Italic,
		emoji:  f.Emoji,
		behind: s.namedBehind(f.Family),
	}
}

// namedBehind are the machine's families that listed names behind the first the set or the machine has,
// nil for none. It is kept for each list, and the last one asked for apart: every text drawn and every
// character a font lacks asks for it, and most of them for the list of the one before.
func (s *Set) namedBehind(listed []string) *familyList {
	if len(listed) < 2 {
		return nil
	}
	if s.lastBehind.known && slices.Equal(s.lastBehind.listed, listed) {
		return s.lastBehind.list
	}
	key := keyOf(computed.Font{Family: listed})
	list, ok := s.behind[key]
	if !ok {
		list = s.listOf(s.familiesBehind(listed))
		if s.behind == nil {
			s.behind = map[chainKey]*familyList{}
		}
		s.behind[key] = list
	}
	s.lastBehind = lastBehind{listed: listed, list: list, known: true}

	return list
}

// lastBehind is the list namedBehind gave last, and the font list it is of.
type lastBehind struct {
	listed []string
	list   *familyList
	known  bool
}

// listOf is the one familyList of names, nil for none.
func (s *Set) listOf(names []string) *familyList {
	if len(names) == 0 {
		return nil
	}
	key := strings.Join(names, "\n")
	list, ok := s.lists[key]
	if !ok {
		if s.lists == nil {
			s.lists = map[string]*familyList{}
		}
		list = &familyList{names: names}
		s.lists[key] = list
	}

	return list
}

// familiesBehind are the machine's families that listed names behind the first that the set or the machine
// has.
func (s *Set) familiesBehind(listed []string) []string {
	var names []string
	first := true
	for _, entry := range listed {
		family := s.familyOf(entry)
		if family == "" {
			continue
		}
		if !first && s.installed.family(family) != nil {
			names = append(names, family)
		}
		first = false
	}

	return names
}

// classOf is that of the first of listed that is a generic family or one the set or
// the machine has, with the generic families behind that one, else that of the initial
// family.
func (s *Set) classOf(listed []string) fallbackClass {
	for i, entry := range listed {
		name, quoted := computed.FamilyName(entry)
		generic := strings.ToLower(name)
		if quoted {
			generic = ""
		}
		switch generic {
		case genericSerif:
			return classSerif
		case genericMono:
			return classMono
		case genericSans:
			return classSans
		case genericSystem:
			if classesByGeneric {
				return classOfGeneric(listed[i+1:])
			}

			return classSans
		}
		if !computed.NamesFamily(entry) {
			continue
		}
		if s.has(name) || s.hasWeb(name) || s.installed != nil && s.installedFamily(name) != "" {
			return classNamed(name, listed[i+1:])
		}
	}
	return classNamed(s.initialFamily(), nil)
}

// fallsBack reports whether r is drawn by a glyph some face may have:
// not a space, a control, a format character or a variation selector,
// which the face of the text round them takes.
func fallsBack(r rune) bool {
	return unicode.IsGraphic(r) && !unicode.IsSpace(r) && !unicode.Is(unicode.Variation_Selector, r)
}

// systemGlyph is the installed face drawing r in f where no face of f
// has it, and its glyph there: nil when the set has no such fallback,
// the machine has no face for r, or the face is still being looked for.
func (s *Set) systemGlyph(f computed.Font, r rune) (*Face, sfnt.GlyphIndex) {
	if !s.fallback.on || s.installed == nil || !fallsBack(r) {
		return nil, 0
	}
	cx := s.contextOf(f)
	key := fallbackKey{r, cx}
	c, ok := s.fallback.chosen[key]
	if !ok {
		var settled bool
		if c, settled = s.choose(r, cx); !settled {
			return nil, 0
		}
		if s.fallback.chosen == nil {
			s.fallback.chosen = map[fallbackKey]*Face{}
		}
		s.fallback.chosen[key] = c
		if c != nil {
			s.assign(cx, c, r)
		}
	}
	if c == nil {
		return nil, 0
	}
	g, err := c.font.GlyphIndex(&s.buf, r)
	if err != nil || g == 0 {
		return nil, 0
	}
	return c, g
}

// assign has c draw r in cx. What is measured stays: r had no face yet, so no text kept
// holds it but one measured while the coverage was read, which landCoverage forgets.
func (s *Set) assign(cx fallbackContext, c *Face, r rune) {
	if s.fallback.drawn == nil {
		s.fallback.drawn = map[fallbackContext]*fallbackFaces{}
	}
	d := s.fallback.drawn[cx]
	if d == nil {
		d = &fallbackFaces{runes: map[*Face][]rune{}}
		s.fallback.drawn[cx] = d
	}
	if _, ok := d.runes[c]; !ok {
		d.faces = append(d.faces, c)
	}
	d.runes[c] = append(d.runes[c], r)
	s.fallback.gen++
}

// choose is the face drawing r in cx, settled false while the coverage
// of the machine's fonts it needs is read: for an emoji, the machine's
// font of them; the first the font list names that has r; the first in the order of
// the system's library, where there is one; the first face of
// the platform's families for r and cx that has r; for a character of no
// script, one already chosen in cx; then the first installed family, by name,
// that has it; and the font of emoji for what is in no other, as 🏳.
func (s *Set) choose(r rune, cx fallbackContext) (*Face, bool) {
	if c := s.pictureOf(r, cx); c != nil {
		return c, true
	}
	if c := s.inNamedBehind(r, cx); c != nil {
		return c, true
	}

	if order := s.installed.order; order != nil {
		sorted := order.in(cx.lang)
		if s.waitsFor(sorted.done) {
			return nil, false
		}
		if c := s.inLibrarysOrder(sorted, r, cx); c != nil {
			return c, true
		}
	}

	_, ok := scriptOf(r)
	cjk := cjkCommon(r)
	for _, p := range preferred(r, cx.locale, cx.class) {
		fam := s.installed.family(p.name)
		if fam == nil {
			continue
		}
		weight := p.regular
		if cx.bold {
			weight = p.bold
		}
		if weight == 0 {
			weight = cx.weight()
		}
		if c := s.outlineFace(fam, closestFace(fam.faces, weight, cx.italic), r); c != nil {
			return c, true
		}
	}
	if !ok && !cjk {
		if d := s.fallback.drawn[cx]; d != nil {
			for _, c := range d.faces {
				if !c.file.coverage().pictures && s.hasGlyph(c, r) {
					return c, true
				}
			}
		}
	}
	families, done := s.installed.covered()
	if !done {
		s.waitsFor(s.installed.coverage())
		return nil, false
	}
	for _, fam := range families {
		if c := s.outlineFace(fam, closestFace(fam.faces, cx.weight(), cx.italic), r); c != nil {
			return c, true
		}
	}

	return s.firstWith(r, cx, slices.Values(emojiFamilies)), true
}

// emojiFamilies are the fonts of emoji of macOS, Windows and Linux.
//
//nolint:gochecknoglobals // a table, never written
var emojiFamilies = []string{"Apple Color Emoji", "Segoe UI Emoji", "Noto Color Emoji"}

// pictureOf is the machine's font of emoji where r is one that no selector has to ask for, nil
// for another character, a text that has them as text, or a machine without such a font.
func (s *Set) pictureOf(r rune, cx fallbackContext) *Face {
	if !unicode.Is(drawnAsEmoji, r) || cx.emoji == computed.TextEmoji {
		return nil
	}

	return s.firstWith(r, cx, slices.Values(emojiFamilies))
}

// inNamedBehind is the first of the families cx's font list names, behind the one text is drawn with, that
// has r: a font of pictures too, as the list asks for it.
func (s *Set) inNamedBehind(r rune, cx fallbackContext) *Face {
	return s.firstWith(r, cx, slices.Values(cx.behind.all()))
}

// firstWith is the face of the first of families that has r.
func (s *Set) firstWith(r rune, cx fallbackContext, families iter.Seq[string]) *Face {
	for name := range families {
		family := s.installed.family(name)
		if family == nil {
			continue
		}
		if c := s.fallbackFace(family, closestFace(family.faces, cx.weight(), cx.italic), r); c != nil {
			return c
		}
	}

	return nil
}

// outlineFace is fallbackFace but for a font of pictures: one draws a character that is no emoji, a
// digit too, only where the font list names it.
func (s *Set) outlineFace(fam *installedFamily, f *installedFace, r rune) *Face {
	if f == nil || f.coverage().pictures {
		return nil
	}

	return s.fallbackFace(fam, f, r)
}

// familiesNamedAfter are the families that bear the name of r's script, as Noto Sans Tifinagh: the one
// made for it, where the platform names none.
func familiesNamedAfter(r rune) []preferredFamily {
	for name, table := range unicode.Scripts {
		if unicode.Is(table, r) && table != unicode.Common && table != unicode.Inherited {
			script := strings.ReplaceAll(name, "_", " ")
			return families(w400700, "Noto Sans "+script, "Noto Serif "+script)
		}
	}

	return nil
}

// fallbackFace is f, of fam, parsed once, when its cmap has r and ember
// draws it; nil otherwise. A font that can't be read is passed over
// without a warning: the page never named it.
func (s *Set) fallbackFace(fam *installedFamily, f *installedFace, r rune) *Face {
	if f == nil || skipped(fam.name) {
		return nil
	}
	if cov := f.coverage(); !cov.drawable || !cov.has(r) {
		return nil
	}
	c, ok := s.fallback.read[f]
	if !ok {
		c = &Face{Family: fam.name, Weight: f.weight, Italic: f.italic, file: f}
		if c.parse() != nil {
			c = nil
		}
		if s.fallback.read == nil {
			s.fallback.read = map[*installedFace]*Face{}
		}
		s.fallback.read[f] = c
	}
	if c == nil || !s.hasGlyph(c, r) {
		return nil
	}
	return c
}

// skipped reports whether family is one no fallback draws with: the
// font of placeholders that covers every character.
func skipped(family string) bool {
	return strings.EqualFold(family, "LastResort") || strings.EqualFold(family, "Last Resort")
}

// closestFace is the face of faces nearest weight, in the asked style
// where there is one.
func closestFace(faces []*installedFace, weight int, italic bool) *installedFace {
	var best *installedFace
	score := func(f *installedFace) int {
		d := f.weight - weight
		if d < 0 {
			d = -d
		}
		if f.italic != italic {
			d += 10000
		}
		return d
	}
	for _, f := range faces {
		if best == nil || score(f) < score(best) {
			best = f
		}
	}
	return best
}

// scriptOf is r's script as the platforms' fallback tells them apart:
// shape's, Han and kana besides, false for a character of none.
func scriptOf(r rune) (shape.Tag, bool) {
	switch {
	case unicode.Is(unicode.Han, r):
		return tagHani, true
	case unicode.In(r, unicode.Hiragana, unicode.Katakana):
		return tagKana, true
	}
	return shape.ScriptOf(r)
}

// cjkCommon reports whether r is a character of no script that Chinese,
// Japanese and Korean share: their punctuation, symbols, vertical, small
// and full-width forms, and the kana's prolonged sound mark.
func cjkCommon(r rune) bool {
	switch {
	case r >= 0x3000 && r <= 0x303F, r >= 0x3200 && r <= 0x33FF, r >= 0xFE10 && r <= 0xFE1F,
		r >= 0xFE30 && r <= 0xFE6F, r >= 0xFF00 && r <= 0xFFEF, r == 0x30FB, r == 0x30FC:
		return true
	}
	return false
}

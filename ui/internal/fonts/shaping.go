package fonts

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/shape"
	"github.com/lantervale/ember/internal/varfont"
)

// maxShaped bounds the widths of shaped runs a set keeps.
const maxShaped = 1 << 13

// shapedCost is what a shaped run costs beyond its glyphs and key: the
// run and the map's room for it.
const shapedCost = 64

// shapedRuns are the runs shaped so far, by plan and glyphs, count of
// them and bytes as they are counted: a cache (caches.Cache), dropped
// whole when full.
type shapedRuns struct {
	runs         map[*shape.Plan]map[string]shapedRun
	count, bytes int
	// hits and misses count the runs asked for that were held and were
	// not, drops those dropped full or emptied.
	hits, misses, drops uint64
}

// Stats is what the shaped runs hold and did: the limit is runs.
func (h *shapedRuns) Stats() caches.Stats {
	return caches.Stats{Name: "shaped runs", Entries: h.count, Bytes: h.bytes, Limit: maxShaped,
		Hits: h.hits, Misses: h.misses, Drops: h.drops}
}

// Empty drops every run shaped and starts the counts over: a run asked
// for again is shaped again, to the same glyphs.
func (h *shapedRuns) Empty() {
	h.runs, h.count, h.bytes = nil, 0, 0
	h.hits, h.misses, h.drops = 0, 0, 0
}

// keep holds r, shaped by plan p for the run of key (shape.AppendKey):
// when the runs are full they are dropped whole first.
func (h *shapedRuns) keep(p *shape.Plan, key string, r shapedRun) {
	if h.runs == nil || h.count >= maxShaped {
		h.drops += uint64(h.count) //nolint:gosec // a count of what is held
		h.runs, h.count, h.bytes = map[*shape.Plan]map[string]shapedRun{}, 0, 0
	}
	if h.runs[p] == nil {
		h.runs[p] = map[string]shapedRun{}
	}
	h.runs[p][key] = r
	h.count++
	h.bytes += shapedCost + len(key) + 4*(len(r.advances)+len(r.starts))
}

// smallCapitals are the features of small capitals drawn from both cases.
const smallCapitals = "smcp,c2sc"

// Features of capitals, as Caps tells them apart.
const (
	tagSmcp = "smcp"
	tagUnic = "unic"
)

// featureSettings is features, HarfBuzz's, as font-feature-settings
// writes them.
func featureSettings(features string) string {
	fs := shape.ParseFeatures(features)
	parts := make([]string, len(fs))
	for i, f := range fs {
		parts[i] = fmt.Sprintf("%q %d", f.Tag.String(), f.Value)
	}
	return strings.Join(parts, ", ")
}

// Installed reports whether c is a font of the machine's: a family of it, or one a page
// names by local().
func (c *Face) Installed() bool { return c.file != nil || c.web != nil && c.web.Installed }

// Layout is c's layout tables, those its text is measured with, to draw it with too; nil while its file is on its
// way.
func (c *Face) Layout() *shape.Font {
	if c.font == nil {
		return nil
	}

	return c.layout()
}

// layout is c's layout tables, read once.
func (c *Face) layout() *shape.Font {
	switch {
	case c.shaper != nil:
	case c.Installed():
		c.shaper = shape.ParseInstalled(c.font, c.TTF, 0)
	default:
		c.shaper = shape.Parse(c.font, c.TTF)
	}

	return c.shaper
}

// joined is features with the face's own among them (shape.Splice).
func (c *Face) joined(features string) string { return shape.Splice(features, c.Look.Features) }

// plan is c's plan for runs in script with features at instance at of
// a variable font, nil for its default.
func (c *Face) plan(script shape.Tag, features string, at varfont.Coords) *shape.Plan {
	if at == nil {
		return c.layout().Plan(script, c.joined(features))
	}
	return c.layout().PlanAt(script, c.joined(features), c.Variable(), at)
}

// shapedRun is a run shaped: its width in its face's units, and each of
// its glyphs' advance and the glyph of the run its cluster starts at.
type shapedRun struct {
	width    int32
	advances []int32
	starts   []int32
}

// part is the bytes [from, to) of a text measured whose glyphs its width
// counts, a glyph a part's where its cluster starts: all of them where to
// is negative.
type part struct{ from, to int }

// all is the part that is the whole text.
var all = part{0, -1} //nolint:gochecknoglobals // a constant of a struct type

func (p part) has(i int) bool { return p.to < 0 || i >= p.from && i < p.to }

// in is p in the text from byte at of the one it is a part of, empty
// where it ends before.
func (p part) in(at int) part {
	if p.to < 0 {
		return p
	}
	return part{max(p.from-at, 0), max(p.to-at, 0)}
}

// covers reports whether every glyph of run, clustered by bytes, is p's.
func (p part) covers(run []shape.Glyph) bool {
	return p.to < 0 || len(run) == 0 || p.has(int(run[0].Cluster)) && p.has(int(run[len(run)-1].Cluster))
}

// shaped is the advance of the glyphs own has of run, glyphs of c, in
// c's units at instance at of a variable font (nil for its default):
// shaped with f's features, in script, when its layout does anything to
// them, else the sum of their advances.
func (s *Set) shaped(c *Face, script shape.Tag, f computed.Font, run []shape.Glyph, at varfont.Coords,
	ctx context, own part) float32 {
	p := c.plan(script, f.Features, at)
	if f.Backwards {
		p = p.Backwards()
	}
	if !p.Touches(run) {
		return s.unshaped(c, run, at, own)
	}
	r := s.shapedRun(p, run, ctx)
	if s.tallies == nil && own.covers(run) {
		s.counted += len(r.advances)
		return float32(r.width)
	}
	var w float32
	for k, a := range r.advances {
		if at := int(run[r.starts[k]].Cluster); own.has(at) {
			w += float32(a)
			s.tally(at, float32(a))
		}
	}
	return w
}

// unshaped is the sum of the advances of the glyphs own has of run, in
// c's units at instance at. A default ignorable character takes no room, as in HarfBuzz,
// even where the face has a glyph for it, as Menlo has for U+FEFF.
func (s *Set) unshaped(c *Face, run []shape.Glyph, at varfont.Coords, own part) float32 {
	if at != nil {
		var w float32
		for _, g := range run {
			if own.has(int(g.Cluster)) && !shape.DefaultIgnorable(g.Char) {
				a := c.web.vf.Advance(g.ID, at)
				w += a
				s.tally(int(g.Cluster), a)
			}
		}
		return w
	}
	ppem := fixed.I(int(c.upem))
	var w int64
	for _, g := range run {
		if !own.has(int(g.Cluster)) || shape.DefaultIgnorable(g.Char) {
			continue
		}
		a, err := c.font.GlyphAdvance(&s.buf, sfnt.GlyphIndex(g.ID), ppem, font.HintingNone)
		if err != nil {
			a = 0
		}
		w += int64(a)
		s.tally(int(g.Cluster), float32(a>>6))
	}
	return float32(w >> 6)
}

// shapedRun is run shaped by p between ctx, kept for the next time the
// same characters and glyphs are.
func (s *Set) shapedRun(p *shape.Plan, run []shape.Glyph, ctx context) shapedRun {
	if !p.Joins() {
		ctx = context{}
	}
	key := shape.AppendKey(s.key[:0], run, ctx.before, ctx.after)
	s.key = key

	r, ok := s.shapedRuns.runs[p][string(key)]
	if ok {
		s.shapedRuns.hits++
		return r
	}
	s.shapedRuns.misses++
	k := 0
	s.scratch = append(s.scratch[:0], run...)
	r.advances = make([]int32, 0, len(run))
	r.starts = make([]int32, 0, len(run))
	for _, g := range p.ShapeIn(s.scratch, ctx.before, ctx.after) {
		r.width += g.Advance
		r.advances = append(r.advances, g.Advance)
		for k > 0 && run[k].Cluster > g.Cluster {
			k--
		}
		for k+1 < len(run) && run[k+1].Cluster <= g.Cluster {
			k++
		}
		r.starts = append(r.starts, int32(k))
	}
	s.shapedRuns.keep(p, string(key), r)
	return r
}

// context is the text before a run of glyphs and after it, as much as
// shaping reads.
type context struct{ before, after string }

// contextBytes is more than the characters of context shaping reads.
const contextBytes = 32

// around is the context of run, glyphs of text clustered by their bytes,
// in text between before and after.
func around(text string, run []shape.Glyph, before, after string) context {
	if len(run) == 0 || before == "" && after == "" && len(run) == utf8.RuneCountInString(text) {
		return context{}
	}
	last := run[len(run)-1]
	start, end := int(run[0].Cluster), int(last.Cluster)+utf8.RuneLen(last.Char)
	b, a := before+text[:start], text[end:]+after
	if len(b) > contextBytes {
		b = b[len(b)-contextBytes:]
	}
	if len(a) > contextBytes {
		a = a[:contextBytes]
	}
	return context{strings.ToValidUTF8(b, ""), strings.ToValidUTF8(a, "")}
}

// Carets is where a caret stands before each character of text and after
// its last, from its start: text shaped as one with lead before it and
// trail after it, between before and after (box.CaretFonts). A glyph's
// advance is the character's its cluster starts at, so a kerned pair's
// kerning is its first's, and a ligature's is shared evenly among the
// grapheme clusters it draws, as Chrome places carets; one the text
// before starts draws the characters it takes at no width. A caret inside
// a grapheme cluster stands at its start. starts reports for each place
// whether a glyph's cluster starts there, as the text's end does: Chrome
// breaks no line inside a ligature.
func (s *Set) Carets(f computed.Font, text, lead, trail, before, after string) ([]float32, []bool) {
	n := utf8.RuneCountInString(text) + 1
	xs, starts := make([]float32, 0, n), make([]bool, n)
	// held are where the grapheme clusters drawn by the glyphs of the
	// last cluster to start one begin in xs, shared those glyphs' advance.
	var x float64
	var shared float32
	var held []int
	share := func() {
		for k, i := range held {
			end := len(xs)
			if k+1 < len(held) {
				end = held[k+1]
			}
			for j := i; j < end; j++ {
				xs[j] += shared * float32(k) / float32(len(held))
			}
		}
		x += float64(shared)
		held, shared = held[:0], 0
	}
	s.eachAdvance(f, text, lead, trail, before, after, func(g string, w float32, glyphs int) {
		if glyphs > 0 {
			share()
			starts[len(xs)] = true
		}
		shared += w
		held = append(held, len(xs))
		for range g {
			xs = append(xs, float32(x))
		}
	})
	share()
	starts[len(xs)] = true
	return append(xs, float32(x)), starts
}

// eachAdvance calls do with each grapheme cluster of text, its advance as
// AdvanceAmid has it and how many glyphs start in it, text shaped once
// whatever its length. Only capitals made of a scaled face, shaped apart
// from the text beside them, are measured cluster by cluster.
func (s *Set) eachAdvance(f computed.Font, text, lead, trail, before, after string,
	do func(cluster string, width float32, glyphs int)) {
	whole := lead + text + trail
	var t *tallies
	if s.Caps(f, whole).SmallCaps(text) == nil {
		t = newTallies(text, len(lead), len(whole))
		if !shape.JoinsAcross(before, after) {
			before, after = "", ""
		}
		s.tallies = t
		s.measureIn(f, whole, before, after, part{len(lead), len(lead) + len(text)})
		s.tallies = nil
	}

	rest, state := text, -1
	var g string
	for i, at := 0, 0; rest != ""; i++ {
		g, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		end := at + len(g)
		if t != nil {
			do(g, t.widths[i], t.glyphs[i])
		} else {
			s.counted = 0
			width := s.AdvanceAmid(f, g, lead+text[:at], text[end:]+trail, before, after)
			do(g, width, s.counted)
		}
		at = end
	}
}

// SpaceTies reports whether f's face shapes a space with the words on
// either side of it, kerning or joining them, as Chrome then shapes the
// whole run: a word's width takes its kerning with the space after it,
// and the space's its kerning with the word after it.
func (s *Set) SpaceTies(f computed.Font) bool {
	c := s.Face(f)
	if ch := s.chained(f); ch != nil {
		c = ch.first()
	}
	if c == nil || c.font == nil {
		return false
	}
	g, err := c.font.GlyphIndex(&s.buf, ' ')
	if err != nil || g == 0 {
		return false
	}
	return c.plan(shape.MakeTag("latn"), f.Features, c.Instance(f)).Mentions(uint16(g))
}

// capsFeatures are the features that draw f's capitals with c, as
// Chrome takes them from a face that has them: "" when c has none of
// them, and f's capitals are synthesised.
func capsFeatures(c *Face, f computed.Font, script shape.Tag) string {
	if c == nil || c.font == nil {
		return ""
	}
	l := c.layout()
	has := func(tags ...string) bool {
		for _, t := range tags {
			if !l.Has(script, shape.MakeTag(t)) {
				return false
			}
		}
		return true
	}
	switch f.Caps {
	case computed.SmallCaps:
		if has(tagSmcp) {
			return tagSmcp
		}
	case computed.AllSmallCaps:
		if has(tagSmcp, "c2sc") {
			return smallCapitals
		}
	case computed.PetiteCaps:
		if has("pcap") {
			return "pcap"
		}
		if has(tagSmcp) {
			return tagSmcp
		}
	case computed.AllPetiteCaps:
		if has("pcap", "c2pc") {
			return "pcap,c2pc"
		}
		if has(tagSmcp, "c2sc") {
			return smallCapitals
		}
	case computed.Unicase:
		if has(tagUnic) {
			return tagUnic
		}
		if has(tagSmcp, "c2sc") {
			return smallCapitals
		}
	case computed.TitlingCaps:
		if has("titl") {
			return "titl"
		}
	case computed.NormalCaps, computed.UnicaseFeatures:
	}
	return ""
}

// Caps is f as its text is drawn: its capitals turned into the
// features of its face that draw them, when the face has them, else
// left for SmallCaps to synthesise.
func (s *Set) Caps(f computed.Font, text string) computed.Font {
	if f.Caps == computed.NormalCaps {
		return f
	}
	c := s.Face(f)
	if ch := s.chained(f); ch != nil {
		c = ch.first()
	}
	feats := capsFeatures(c, f, shape.Script(text))
	switch {
	case feats == "":
		return f
	case f.Caps == computed.Unicase && feats != tagUnic && f.Synthesis&computed.NoSyntheticSmallCaps != 0:
		// Nothing made up: the lowercase takes the face's small capitals,
		// as Chrome draws it.
		feats = tagSmcp
	case f.Caps == computed.Unicase && feats != tagUnic:
		// What is not lowercase takes them, the rest as it is (SmallCaps).
		f.Caps = computed.UnicaseFeatures
		return f
	}
	f.Caps = computed.NormalCaps
	if strings.Contains(f.Features, "|") {
		feats += "," + f.Features
	} else {
		feats += "|" + f.Features
	}
	f.Features = feats
	return f
}

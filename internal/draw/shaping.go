package draw

import (
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/shape"
	"github.com/lantervale/ember/render"
)

// maxShapedRuns bounds the shaped runs a font keeps.
const maxShapedRuns = 1 << 12

// indexKey is a glyph of a face by its index, rasterized at a phase.
type indexKey struct {
	face  int
	idx   sfnt.GlyphIndex
	phase int
}

// item is what a line of text is drawn as, one after the other: a
// glyph, a picture, or the end of the line.
type item struct {
	newline bool
	pic     *render.Texture
	// r is the first character of the glyph's cluster, and g its glyph:
	// what is drawn unless shaped is set, when idx of g's face is.
	r      rune
	g      glyph
	shaped bool
	idx    sfnt.GlyphIndex
	// advance is how far the glyph moves the pen, kerning included, and
	// offset how far it is drawn from the pen, y down, in the font's
	// points.
	advance float32
	offset  geom.Vec2
	// spaced is how many of the grapheme clusters the item draws
	// letter-spacing follows (shape.SpacedIn).
	spaced int
	// at is where the first character of its cluster is in the text, in bytes.
	at int
}

// pending is a character of a run of one face waiting to be shaped:
// the first of its cluster, whose glyph is g, or one after it, glyph
// idx of the face.
type pending struct {
	r       rune
	g       glyph
	idx     sfnt.GlyphIndex
	cluster int32
	first   bool
	// spaced is whether letter-spacing follows the cluster it starts.
	spaced bool
	at     int
	// picture is whether the glyph is the emoji font's though the text's font has the character.
	picture bool
}

// planMemo is the plan a face shapes with last asked for.
type planMemo struct {
	script   shape.Tag
	features string
	// backwards is whether its runs are shown from their last character.
	backwards bool
	plan      *shape.Plan
}

// plan is face's plan for runs in script with features after its own,
// at the instance its look draws, for the direction f's text is shown in.
func (f *Font) plan(face int, script shape.Tag, features string) *shape.Plan {
	if f.memos == nil {
		f.memos = make([]planMemo, len(f.layouts))
	}
	m := &f.memos[face]
	if m.plan == nil || m.script != script || m.features != features || m.backwards != f.backwards {
		spliced := shape.Splice(features, f.looks[face].Features)
		p := f.layouts[face].Plan(script, spliced)
		if v := f.looks[face].varied(); v != nil {
			p = f.layouts[face].PlanAt(script, spliced, v.Font, v.Coords)
		}
		if f.backwards {
			p = p.Backwards()
		}
		*m = planMemo{script, features, f.backwards, p}
	}
	return m.plan
}

// round is the text round a text drawn: before and after, which it is
// shaped between as HarfBuzz's context, and nearer it lead and trail,
// which it is shaped as one with.
type round struct{ before, after, lead, trail string }

// joins reports whether s is of a script whose letters join.
func joins(s string) bool { return shape.Cursive(shape.Script(s)) }

// items calls fn with what s is drawn as, shaped with features after
// each face's own: each run of clusters one face draws shaped together,
// a picture or a character no face has breaking the run. Text right to
// left is shaped in its order and each line given from its end, its
// characters that have mirror images drawn as them. The text of ctx
// round s is what each run is shaped between with the rest of s, so that
// its letters join with those beside it; lead and trail are shaped as
// one with s, and only the glyphs whose clusters start in s given.
func (f *Font) items(s, features string, rtl bool, ctx round, fn func(item)) {
	if rtl {
		line := f.line[:0]
		ctx.lead, ctx.trail = mirrored(ctx.lead), mirrored(ctx.trail)
		f.backwards = true
		f.items(mirrored(s), features, false, ctx, func(it item) {
			if !it.newline {
				line = append(line, it)
				return
			}
			for i := len(line) - 1; i >= 0; i-- {
				fn(line[i])
			}
			line = line[:0]
			fn(it)
		})
		f.backwards = false
		for i := len(line) - 1; i >= 0; i-- {
			fn(line[i])
		}
		f.line = line[:0]
		return
	}
	if ctx.lead != "" || ctx.trail != "" {
		f.amid(s, features, ctx, fn)
		return
	}
	before, after := ctx.before, ctx.after
	run := f.pending[:0]
	face := -1
	var clusters int32
	script, spacing := shape.Script(s), shape.ScriptAfter(before, s)
	at, start, end := 0, 0, 0
	asks := shape.MayAskForEmoji(s)
	flush := func() {
		if len(run) > 0 {
			f.shapeRun(face, run, clusters, script, features, around{tail(before + s[:start]), head(s[end:] + after)}, fn)
		}
		run, clusters = run[:0], 0
	}
	eachCluster(s, func(c string, first rune) {
		from := at
		at += len(c)
		if first == '\n' || first == '\r' {
			flush()
			fn(item{newline: true, at: from})
			return
		}
		if tex, ok := f.picture(c); ok {
			flush()
			fn(item{pic: tex, advance: f.size, spaced: 1, at: from})
			return
		}
		for _, r := range c {
			if sc, ok := shape.ScriptOf(r); ok {
				if sc != script {
					flush()
					script = sc
				}
				spacing = sc
				break
			}
		}
		spaced := shape.SpacedIn(spacing, first)
		g, picture := f.glyph(first), false
		if asks {
			g, picture = f.asEmoji(c, first, g)
		}
		if g.idx == 0 && len(f.layouts) > 0 && f.layouts[0].Decomposes(first) {
			g.face = 0
		} else if g.idx == 0 || f.plan(g.face, script, features).Inert() {
			flush()
			fn(item{r: first, g: g, shaped: picture, idx: g.idx, advance: g.advance, spaced: count(spaced), at: from})
			return
		}
		if g.face != face {
			flush()
			face = g.face
		}
		if len(run) == 0 {
			start = from
		}
		end = at
		run = f.cluster(append(run, pending{r: first, g: g, idx: g.idx, cluster: clusters, first: true, spaced: spaced,
			at: from, picture: picture}), face, c[utf8.RuneLen(first):], clusters)
		clusters++
	})
	flush()
	f.pending = run
}

// asEmoji is the glyph of first, which cluster starts, in a font of emoji where the cluster asks for one, and
// true; else g, the glyph it has in the text's font.
func (f *Font) asEmoji(cluster string, first rune, g glyph) (glyph, bool) {
	if !shape.AskedAsEmoji(first, cluster[utf8.RuneLen(first):]) {
		return g, false
	}
	if emoji, ok := f.emojiGlyph(cluster, first); ok {
		return emoji, true
	}

	return g, false
}

// emojiGlyph is the glyph of first in the face that draws cluster, which a selector or a tone makes an emoji:
// the first of colour that has the whole of it, else the one layout gives such clusters to.
func (f *Font) emojiGlyph(cluster string, first rune) (glyph, bool) {
	machines := -1
	for face, only := range f.only {
		if machines < 0 && len(only) > 0 && Covers(only, shape.TheMachinesEmoji) {
			machines = face
		}
		if f.colours[face] == nil || !Covers(only, first) {
			continue
		}
		if f.hasWhole(face, cluster) {
			return f.glyphIn(face, first)
		}
	}
	if machines < 0 {
		return glyph{}, false
	}

	return f.glyphIn(machines, first)
}

func (f *Font) hasWhole(face int, cluster string) bool {
	for _, r := range cluster {
		if !shape.InCluster(r) {
			continue
		}
		if idx, err := f.sources[face].GlyphIndex(&f.buf, r); err != nil || idx == 0 {
			return false
		}
	}

	return true
}

// glyphIn is r's glyph in face, whatever face stands before it, false where it has none.
func (f *Font) glyphIn(face int, r rune) (glyph, bool) {
	idx, err := f.sources[face].GlyphIndex(&f.buf, r)
	if err != nil || idx == 0 {
		return glyph{}, false
	}
	key := indexKey{face, idx, 0}
	if g, ok := f.indexed[key]; ok {
		return g, true
	}

	g := f.rasterIndex(face, idx, -1, 0)
	f.indexed[key] = g

	return g, true
}

// amid is items for s shaped as one with ctx's lead and trail: the items
// whose clusters start in s.
func (f *Font) amid(s, features string, ctx round, fn func(item)) {
	from, to := len(ctx.lead), len(ctx.lead)+len(s)
	f.items(ctx.lead+s+ctx.trail, features, false, round{before: ctx.before, after: ctx.after}, func(it item) {
		if it.at >= from && it.at < to {
			it.at -= from
			fn(it)
		}
	})
}

// cluster appends to run the characters after the first of cluster n,
// rest, that face draws, and those its shaping reads though it lacks
// them.
func (f *Font) cluster(run []pending, face int, rest string, n int32) []pending {
	g := run[len(run)-1].g
	for _, r := range rest {
		idx, err := f.sources[face].GlyphIndex(&f.buf, r)
		if err == nil && (idx != 0 || r == zwj || r == zwnj || shape.VariationSelector(r)) {
			run = append(run, pending{r: r, g: g, idx: idx, cluster: n})
		}
	}
	return run
}

// The joiners a run keeps when its face lacks them, for its shaping, as
// it keeps variation selectors, which the face may draw with their base.
const (
	zwnj = 0x200C
	zwj  = 0x200D
)

// around is the text before a run and after it, as much as its
// shaping reads.
type around struct{ before, after string }

// contextBytes is more than the characters of context shaping reads.
const contextBytes = 32

// tail is the end of s shaping reads before a run.
func tail(s string) string {
	if len(s) <= contextBytes {
		return s
	}
	s = s[len(s)-contextBytes:]
	for len(s) > 0 && !utf8.RuneStart(s[0]) {
		s = s[1:]
	}
	return s
}

// head is the start of s shaping reads after a run.
func head(s string) string {
	if len(s) <= contextBytes {
		return s
	}
	s = s[:contextBytes]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

// mirrored is s with each character that has a mirror image drawn as
// it, as text right to left draws it (UAX #9, L4).
func mirrored(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { _, ok := shape.Mirror(r); return ok }) {
		return s
	}
	return strings.Map(func(r rune) rune {
		m, _ := shape.Mirror(r)
		return m
	}, s)
}

// shapeRun calls fn with the glyphs run, characters face draws of n
// clusters, is drawn as: each cluster its first character's glyph where
// the face's layout changes nothing.
func (f *Font) shapeRun(face int, run []pending, n int32, script shape.Tag, features string, ctx around,
	fn func(item)) {
	p := f.plan(face, script, features)
	glyphs := f.run[:0]
	starts := f.starts[:0]
	for i, c := range run {
		if c.first {
			starts = append(starts, i)
		}
		glyphs = append(glyphs, shape.Glyph{ID: uint16(c.idx), Cluster: c.cluster, Char: c.r})
	}
	f.run, f.starts = glyphs, starts
	if !p.Touches(glyphs) {
		for _, c := range run {
			if c.first {
				fn(item{
					r: c.r, g: c.g, shaped: c.picture, idx: c.g.idx,
					advance: c.g.advance, spaced: count(c.spaced), at: c.at,
				})
			}
		}
		return
	}
	shaped := f.shaped(p, glyphs, ctx)
	scale := f.size * f.looks[face].scale() / float32(f.sources[face].UnitsPerEm())
	for i, sg := range shaped {
		advance := float32(sg.Advance)
		c := run[starts[sg.Cluster]]
		next := n
		if i+1 < len(shaped) {
			next = shaped[i+1].Cluster
		}
		spaced := 0
		for k := sg.Cluster; k < next; k++ {
			spaced += count(run[starts[k]].spaced)
		}
		fn(item{
			r: c.r, g: c.g, shaped: c.picture || sg.ID != uint16(c.g.idx), idx: sfnt.GlyphIndex(sg.ID),
			advance: advance * scale,
			offset:  geom.V2(float32(sg.XOffset)*scale, -float32(sg.YOffset)*scale),
			spaced:  spaced,
			at:      c.at,
		})
	}
}

// shaped is glyphs shaped by p, kept for the next time the same run, of
// the same characters and glyphs in the same clusters, is.
func (f *Font) shaped(p *shape.Plan, glyphs []shape.Glyph, ctx around) []shape.Glyph {
	if !p.Joins() {
		ctx = around{}
	}
	key := shape.AppendKey(f.key[:0], glyphs, ctx.before, ctx.after)
	f.key = key

	runs := f.shapedRuns[p]
	if out, ok := runs[string(key)]; ok {
		return out
	}
	out := p.ShapeIn(slices.Clone(glyphs), ctx.before, ctx.after)
	if f.shapedRuns == nil || f.shapedCount >= maxShapedRuns {
		f.shapedRuns, f.shapedCount = map[*shape.Plan]map[string][]shape.Glyph{}, 0
	}
	if f.shapedRuns[p] == nil {
		f.shapedRuns[p] = map[string][]shape.Glyph{}
	}
	f.shapedRuns[p][string(key)] = out
	f.shapedCount++
	return out
}

// drawn is the glyph it draws at phase: its character's, or the one
// shaping put in its place.
func (f *Font) drawn(it item, phase int) glyph {
	if !it.shaped {
		return f.glyphAt(it.r, phase)
	}
	key := indexKey{it.g.face, it.idx, phase}
	if g, ok := f.indexed[key]; ok {
		return g
	}
	g := f.rasterIndex(it.g.face, it.idx, -1, phase)
	f.indexed[key] = g
	return g
}

// count is 1 for true, 0 for false.
func count(b bool) int {
	if b {
		return 1
	}
	return 0
}

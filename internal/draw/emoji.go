package draw

import (
	"unicode/utf8"

	"github.com/lantervale/ember/internal/shape"
)

// emojiCut is a cluster of a text that a font of emoji draws whole, from start to end, and the glyph there of the
// character that starts it.
type emojiCut struct {
	start, end int
	g          glyph
}

// emojiCuts are the clusters of s that a selector, a tone or how f has its signs makes emoji, and that a font
// of the text has.
func (f *Font) emojiCuts(s string) []emojiCut {
	var cuts []emojiCut
	at := 0
	eachCluster(s, func(c string, first rune) {
		start := at
		at += len(c)
		if !f.signs.AskedAsEmoji(first, c[utf8.RuneLen(first):]) {
			return
		}
		if _, own := f.picture(c); own {
			return
		}
		if g, ok := f.emojiGlyph(c, first); ok {
			cuts = append(cuts, emojiCut{start, at, g})
		}
	})

	return cuts
}

// roundEmoji is items for a text with the clusters of cuts: what stands between them is drawn as any text, so
// that no other text asks for emoji letter by letter.
func (f *Font) roundEmoji(s string, cuts []emojiCut, features string, ctx round, fn func(item)) {
	from := 0
	for _, cut := range append(cuts, emojiCut{start: len(s), end: len(s)}) {
		if from < cut.start {
			f.between(s, from, cut.start, features, ctx, fn)
		}
		if cut.start < cut.end {
			f.emojiItems(s[cut.start:cut.end], cut.start, cut.g, features, fn)
		}
		from = cut.end
	}
}

// between is items for the text of s from start to end, with the rest of s round it. It is apart from the loop
// over the cuts, in which its func would be made anew on the heap, and that of every text with it.
func (f *Font) between(s string, start, end int, features string, ctx round, fn func(item)) {
	amid := round{before: ctx.before + s[:start], after: s[end:] + ctx.after}
	f.items(s[start:end], features, false, amid, func(it item) {
		it.at += start
		fn(it)
	})
}

// emojiItems are the items of cluster, at byte at of its text, in the face of g, the glyph of the character that
// starts it.
func (f *Font) emojiItems(cluster string, at int, g glyph, features string, fn func(item)) {
	first, size := utf8.DecodeRuneInString(cluster)
	script := shape.Script(cluster)
	spaced := shape.SpacedIn(script, first)
	if f.plan(g.face, script, features).Inert() {
		fn(item{
			r: first, g: g, shaped: true, idx: g.idx, advance: g.advance, spaced: count(spaced), at: at,
		})
		return
	}

	run := []pending{{r: first, g: g, idx: g.idx, first: true, spaced: spaced, at: at}}
	run = f.cluster(run, g.face, cluster[size:], 0)
	f.shapeRun(g.face, run, 1, script, features, around{}, func(it item) {
		if !it.shaped {
			// by its index: the text's own font may have the character too
			it.shaped, it.idx = true, it.g.idx
		}
		fn(it)
	})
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

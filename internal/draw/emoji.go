package draw

import (
	"unicode/utf8"

	"github.com/lantervale/ember/internal/shape"
)

// roundEmoji is items for a text with clusters that a selector or a tone makes emoji, which a font of emoji
// draws whole: the text is cut round them, so that no other text asks for them letter by letter. It reports
// false, and gives nothing, where s has none.
func (f *Font) roundEmoji(s, features string, ctx round, fn func(item)) bool {
	at, start := 0, 0
	plain := func(end int) {
		if start == end {
			return
		}
		from := start
		between := round{before: ctx.before + s[:start], after: s[end:] + ctx.after}
		f.items(s[start:end], features, false, between, func(it item) {
			it.at += from
			fn(it)
		})
	}
	eachCluster(s, func(c string, first rune) {
		from := at
		at += len(c)
		if !shape.AskedAsEmoji(first, c[utf8.RuneLen(first):]) {
			return
		}
		if _, own := f.picture(c); own {
			return
		}
		g, ok := f.emojiGlyph(c, first)
		if !ok {
			return
		}
		plain(from)
		f.emojiItems(c, g, features, func(it item) {
			it.at = from
			fn(it)
		})
		start = at
	})
	if start == 0 {
		return false
	}
	plain(len(s))

	return true
}

// emojiItems are the items of cluster in the face of g, the glyph of the character that starts it.
func (f *Font) emojiItems(cluster string, g glyph, features string, fn func(item)) {
	first, size := utf8.DecodeRuneInString(cluster)
	script := shape.Script(cluster)
	spaced := shape.SpacedIn(script, first)
	if f.plan(g.face, script, features).Inert() {
		fn(item{r: first, g: g, shaped: true, idx: g.idx, advance: g.advance, spaced: count(spaced)})
		return
	}

	run := []pending{{r: first, g: g, idx: g.idx, first: true, spaced: spaced}}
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

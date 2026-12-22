package paint

import (
	"math"
	"unicode/utf8"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/rivo/uniseg"
)

// A text of more bytes than longText is drawn in chunks of about
// textChunk, those in view alone (decision 0296): a line of a million
// characters costs what shows of it. A shorter one is drawn whole.
const (
	longText  = 4096
	textChunk = 1024
)

// chunkContext is how much of the text beside a chunk, in bytes, it is
// shaped as one with: more than a ligature or a kerned pair spans.
const chunkContext = 32

// chunkEnd is where the chunk of text starting at from ends: at the first
// place past textChunk between two ASCII characters, or a grapheme's
// boundary where there is none near.
func chunkEnd(text string, from int) int {
	if len(text)-from <= textChunk {
		return len(text)
	}

	least := from + textChunk
	most := min(least+textChunk, len(text))
	for i := least; i < most; i++ {
		before, after := text[i-1], text[i]
		if before < utf8.RuneSelf && after < utf8.RuneSelf && after != '\n' {
			return i
		}
	}

	return graphemeEnd(text, from, least)
}

// graphemeEnd is the first grapheme boundary of text at or after least,
// read from from.
func graphemeEnd(text string, from, least int) int {
	rest, state := text[from:], -1
	at := from
	for at < least && rest != "" {
		var cluster string
		cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		at += len(cluster)
	}

	return at
}

// chunkShaping is the text round text[a:b], a chunk of the stretch
// text[from:to]: the ends of the stretch beside it, which it is shaped as
// one with, and past them the text round the fragment, as between has it.
func (p *painter) chunkShaping(text string, a, b, from, to int) shaping {
	lead := lastBytes(text[from:a])
	trail := firstBytes(text[b:to])
	if p.amid != [2]string{} {
		lead = lastBytes(p.amid[0] + lastBytes(text[:a]))
		trail = firstBytes(firstBytes(text[b:]) + p.amid[1])
	}

	sh := shaping{lead: lead, trail: trail}
	if a == from {
		sh.before = p.around[0] + lastBytes(text[:a])
	}
	if b == to {
		sh.after = firstBytes(text[b:]) + p.around[1]
	}
	if p.amid != [2]string{} {
		sh.before, sh.after = p.around[0], p.around[1]
	}

	return sh
}

// lastBytes is the end of s, of at most chunkContext bytes, from a character's start.
func lastBytes(s string) string {
	if len(s) <= chunkContext {
		return s
	}

	at := len(s) - chunkContext
	for at < len(s) && !utf8.RuneStart(s[at]) {
		at++
	}

	return s[at:]
}

// firstBytes is the start of s, of at most chunkContext bytes, to a character's end.
func firstBytes(s string) string {
	if len(s) <= chunkContext {
		return s
	}

	at := chunkContext
	for at > 0 && !utf8.RuneStart(s[at]) {
		at--
	}

	return s[:at]
}

// with is opts shaping a text with sh.
func (sh shaping) with(opts []twod.TextOption) []twod.TextOption {
	out := append([]twod.TextOption(nil), opts...)
	if sh.before != "" || sh.after != "" {
		out = append(out, twod.Between(sh.before, sh.after))
	}
	if sh.lead != "" || sh.trail != "" {
		out = append(out, twod.Amid(sh.lead, sh.trail))
	}

	return out
}

// chunkPlace is where text[from:to] of a long text stands, from where the
// text starts, and its options, shaped with the text round it.
type chunkPlace struct {
	from, to int
	at       float32
	opts     []twod.TextOption
}

// chunksShown calls draw with each chunk in view of text[from:to], a
// stretch of st's text in font f starting at x, gap added after each word
// separator, and returns how wide the stretch is.
func (p *painter) chunksShown(
	x float32,
	text string,
	from, to int,
	st *computed.Computed,
	f computed.Font,
	opts []twod.TextOption,
	gap float32,
	draw func(chunkPlace),
) float32 {
	left, right := p.across(st, f)
	done := float64(0)
	for a := from; a < to; {
		b := chunkEnd(text[:to], a)
		sh := p.chunkShaping(text, a, b, from, to)
		shaped := sh.with(opts)
		width := p.advance(st, f, text[a:b], shaped, sh)
		if gap != 0 {
			width += gap * float32(separators(text[a:b]))
		}

		at := float32(done)
		if x+at < right && x+at+width > left {
			draw(chunkPlace{from: a, to: b, at: at, opts: shaped})
		}
		done += float64(width)
		a = b
	}

	return float32(done)
}

// longStretch draws text[from:to], a stretch of st's text in font f too
// long to draw whole, chunk by chunk, those in view alone, and returns
// how far it takes the text after it.
func (p *painter) longStretch(
	at geom.Vec2,
	text string,
	from, to int,
	st *computed.Computed,
	f computed.Font,
	opts []twod.TextOption,
) float32 {
	return p.chunksShown(at.X, text, from, to, st, f, opts, 0, func(c chunkPlace) {
		place := geom.V2(at.X+c.at, at.Y)
		p.s.Text(place, text[c.from:c.to], c.opts...)
	})
}

// longWords is longStretch for a whole text with a gap between words.
func (p *painter) longWords(
	at geom.Vec2,
	text string,
	st *computed.Computed,
	f computed.Font,
	opts []twod.TextOption,
) float32 {
	return p.chunksShown(at.X, text, 0, len(text), st, f, opts, st.WordGap(), func(c chunkPlace) {
		place := geom.V2(at.X+c.at, at.Y)
		p.spacedWords(place, text, c.from, c.to, st, f, opts)
	})
}

// across is the part of a line where st's text in font f may show, its
// glyphs' overhang, its stroke and its shadows' blur allowed for.
func (p *painter) across(st *computed.Computed, f computed.Font) (float32, float32) {
	view, bounded := p.view(p.clip)
	if !bounded {
		return float32(math.Inf(-1)), float32(math.Inf(1))
	}

	shadows := max(shadowReach(st.TextShadows), shadowReach(st.SelectionShadows))
	reach := 2*max(f.Size, st.Font.Size) + st.TextStroke.Width + shadows

	return view.X - reach, view.X + view.W + reach
}

// intercepts are the stretches of a line of st's text between top and
// bottom its glyphs cross, from where text starts: of a long text, those
// of its chunks in view, text starting at x.
func (p *painter) intercepts(ink box.InkFonts, text string, st *computed.Computed, x, top,
	bottom float32) [][2]float32 {
	all := st.SkipInk == computed.SkipInkAll
	if len(text) <= longText {
		return ink.Intercepts(st.Font, text, st.LetterGap(), st.WordGap(), top, bottom, all)
	}

	var out [][2]float32
	p.chunksShown(x, text, 0, len(text), st, st.Font, nil, st.WordGap(), func(c chunkPlace) {
		chunk := text[c.from:c.to]
		for _, in := range ink.Intercepts(st.Font, chunk, st.LetterGap(), st.WordGap(), top, bottom, all) {
			out = append(out, [2]float32{c.at + in[0], c.at + in[1]})
		}
	})

	return out
}

// separators counts the characters of text word-spacing widens.
func separators(text string) int {
	n := 0
	for _, r := range text {
		if computed.WordSeparator(r) {
			n++
		}
	}

	return n
}

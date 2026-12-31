package draw

import (
	stdcolor "image/color"
	"math"

	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/colourfont"
	"github.com/lantervale/ember/render"
)

// Palette is which of a colour font's palettes its glyphs are drawn
// in, as font-palette has it: Index, or the first for a light or a dark
// background, its entries changed by Overrides.
type Palette struct {
	Index       int
	Light, Dark bool
	Overrides   []colourfont.Override
}

// colourKey is a colour glyph of a face drawn in a text colour, ppem pixels an em.
type colourKey struct {
	face int
	idx  sfnt.GlyphIndex
	ppem float32
	fg   stdcolor.NRGBA
}

// colourGlyph is a colour glyph's picture and where its top-left is
// from the glyph's origin, in its own pixels, over of them to a point of
// the text, y down; tex is nil for one drawn by its outline. onPixels has
// its origin on a whole pixel of the window, as macOS has Apple's emoji.
type colourGlyph struct {
	tex  *render.Texture
	at   geom.Vec2
	size geom.Vec2
	over float32

	onPixels bool
}

// maxColourGlyphs bounds the colour glyphs a font keeps drawn.
const maxColourGlyphs = 1 << 10

// colourOf is glyph idx of face in colour, drawn in the text colour fg at
// ppem pixels an em: a picture for a COLR, bitmap or SVG glyph, none for another.
func (f *Font) colourOf(face int, idx sfnt.GlyphIndex, ppem float32, fg color.Color) colourGlyph {
	if face < 0 || face >= len(f.colours) || f.colours[face] == nil {
		return colourGlyph{}
	}
	cf := f.colours[face]
	look := f.looks[face]
	kind := cf.Kind(uint16(idx))
	if kind == colourfont.None || kind == colourfont.SVG && look.NoSVG {
		return colourGlyph{}
	}
	s := fg.SRGB()
	byte8 := func(v float32) uint8 { return uint8(math.Round(float64(min(max(v, 0), 1)) * 255)) }
	key := colourKey{face, idx, ppem, stdcolor.NRGBA{R: byte8(s[0]), G: byte8(s[1]), B: byte8(s[2]), A: 255}}
	if g, ok := f.colourGlyphs[key]; ok {
		return g
	}
	req := colourfont.Request{PPEM: ppem, Foreground: key.fg, NoSVG: look.NoSVG}
	if p := look.Palette; p != nil {
		req.Palette, req.Overrides = p.Index, p.Overrides
		if p.Light || p.Dark {
			req.Palette = cf.PaletteFor(p.Dark)
		}
	}
	var g colourGlyph
	if img, at, ok := cf.Draw(uint16(idx), req); ok {
		g = colourGlyph{
			tex:  &render.Texture{Image: img},
			at:   geom.V2(float32(at.X), float32(at.Y)),
			size: geom.V2(float32(img.Rect.Dx()), float32(img.Rect.Dy())),
		}
	}
	if f.colourGlyphs == nil || len(f.colourGlyphs) >= maxColourGlyphs {
		f.colourGlyphs = map[colourKey]colourGlyph{}
	}
	f.colourGlyphs[key] = g
	return g
}

// colourItem is the colour glyph it draws in fg, none for a glyph drawn
// by its outline, f being k times the size of the text, on a screen of
// pixels to a point of it.
func (f *Font) colourItem(it item, fg color.Color, k, pixels float32) colourGlyph {
	if len(f.colours) == 0 || it.g.face < 0 {
		return colourGlyph{}
	}
	idx := it.g.idx
	if it.shaped {
		idx = it.idx
	}
	if idx == 0 {
		return colourGlyph{}
	}
	face := it.g.face
	if f.colours[face].Apples() {
		return f.applesGlyph(face, idx, fg, k, pixels)
	}
	g := f.colourOf(face, idx, f.size*oversample*f.looks[face].scale(), fg)
	g.over = oversample * k

	return g
}

// applesGlyph is colourItem for glyph idx of face, Apple's font of emoji: as large and as low as macOS draws it
// on the screen's pixels, though its picture has several to each of those where the screen has few.
func (f *Font) applesGlyph(face int, idx sfnt.GlyphIndex, fg color.Color, k, pixels float32) colourGlyph {
	asked := f.size / k * f.looks[face].scale() * pixels
	drawn := asked
	if f.laidOut[face] != nil {
		drawn = colourfont.ApplesWholePixels(asked)
	}
	finer := max(oversample/pixels, 1)

	g := f.colourOf(face, idx, drawn*finer, fg)
	g.at.Y += colourfont.ApplesDrop(asked) * finer
	g.over = pixels * finer
	g.onPixels = true

	return g
}

// room is how far it moves the pen, in points of the text, f being k times its size: the advance of its glyph, and
// for Apple's emoji the one layout gave it.
func (f *Font) room(it item, k float32) float32 {
	room := it.advance / k
	if !f.grows || it.g.face < 0 || f.laidOut[it.g.face] == nil {
		return room
	}
	em := f.size / k * f.looks[it.g.face].scale()

	return room * colourfont.ApplesEm(em, *f.laidOut[it.g.face]) / em
}

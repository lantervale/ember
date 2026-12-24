//ember:token-free
package css

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// The font and text longhands that set several fields of the computed style,
// described: each computes to one value holding them all.

// asItIs resolves a value that needs nothing of the element.
func asItIs[T any](_ *ctx, value T) T { return value }

// computedFontStyle is font-style computed: whether a slanted face is wanted,
// and the slant.
type computedFontStyle struct {
	italic bool
	slant  computed.FontSlant
}

func describedFontStyle() describedFlagged[specifiedFontStyle, computedFontStyle] {
	return describedFlagged[specifiedFontStyle, computedFontStyle]{
		resolve: (*ctx).resolveFontStyle,
		store: func(c *computed.Computed, s computedFontStyle) {
			c.Font.Italic = s.italic
			c.Font.Slant = s.slant
		},
		inherit: func(dst, src *computed.Computed) {
			dst.Font.Italic = src.Font.Italic
			dst.Font.Slant = src.Font.Slant
		},
		anim: slantMoves(),
	}
}

// resolveFontStyle is font-style on the element. An oblique of 0deg is normal.
func (x *ctx) resolveFontStyle(s specifiedFontStyle) computedFontStyle {
	switch {
	case s.italic:
		return computedFontStyle{italic: true}
	case !s.oblique:
		return computedFontStyle{}
	case s.angle == nil:
		return computedFontStyle{
			italic: true,
			slant:  computed.FontSlant{Oblique: true, Angle: obliqueAngle},
		}
	}

	angle := clampf(float32(x.resolveAngle(*s.angle)), -slantLimit, slantLimit)
	if angle == 0 {
		return computedFontStyle{}
	}

	return computedFontStyle{
		italic: true,
		slant:  computed.FontSlant{Oblique: true, Angle: angle, Given: true},
	}
}

// describedSynthesis is the longhand name of font-synthesis, which sets its own
// bits of the font's Synthesis and leaves the others.
func describedSynthesis(name string) describedFlagged[computed.FontSynthesis, computed.FontSynthesis] {
	own := synthesisBits(name)

	store := func(c *computed.Computed, bits computed.FontSynthesis) {
		c.Font.Synthesis = c.Font.Synthesis&^own | bits
	}
	inherit := func(dst, src *computed.Computed) {
		store(dst, src.Font.Synthesis&own)
	}

	return describedFlagged[computed.FontSynthesis, computed.FontSynthesis]{
		resolve: asItIs[computed.FontSynthesis],
		store:   store,
		inherit: inherit,
		anim:    anim{kind: discrete},
	}
}

// synthesisProp is the font-synthesis-* longhand name in the table's shape:
// described, settled late, and written as the first of its words.
func synthesisProp(name string) prop {
	p := describedSynthesis(name).lateProp(reads(one(readSynthesis(name))))

	return inWords(p, kwAuto, kwNone, kwObliqueOnly)
}

// computedSmoothing is -webkit-font-smoothing computed: at most one of the
// three ways to draw the text's edges, none for auto.
type computedSmoothing struct {
	pixel, exact, subpixel bool
}

func describedSmoothing() describedFlagged[computedSmoothing, computedSmoothing] {
	return describedFlagged[computedSmoothing, computedSmoothing]{
		resolve: asItIs[computedSmoothing],
		store: func(c *computed.Computed, s computedSmoothing) {
			c.PixelText = s.pixel
			c.ExactText = s.exact
			c.SubpixelText = s.subpixel
		},
		inherit: func(dst, src *computed.Computed) {
			dst.PixelText = src.PixelText
			dst.ExactText = src.ExactText
			dst.SubpixelText = src.SubpixelText
		},
		anim: anim{kind: discrete},
	}
}

// computedFill is -webkit-text-fill-color computed: a colour, or none where the
// glyphs are left to color.
type computedFill struct {
	colour color.Color
	filled bool
}

// describedTextFill is -webkit-text-fill-color: a colour, or currentColor, which
// leaves the glyphs to color, as the element's own, inherited or not.
func describedTextFill() describedFlagged[specifiedColour, computedFill] {
	return describedFlagged[specifiedColour, computedFill]{
		resolve: func(x *ctx, s specifiedColour) computedFill {
			if s.Kind == colourCurrent {
				return computedFill{}
			}

			return computedFill{colour: x.resolveColour(s, x.c.Color).c, filled: true}
		},
		store: func(c *computed.Computed, fill computedFill) {
			c.TextFilled = fill.filled
			if fill.filled {
				c.TextFill = fill.colour
			}
		},
		inherit: func(dst, src *computed.Computed) {
			dst.TextFill = src.TextFill
			dst.TextFilled = src.TextFilled
		},
		anim: fillMoves(),
	}
}

// fillMoves is how the colour of the glyphs interpolates: color stands for it
// where it is not set.
func fillMoves() anim {
	return anim{
		kind: interpolated,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			dst.TextFill = lerpColor(a.Fill(), b.Fill(), t)
			dst.TextFilled = true

			return true
		},
		equal: func(a, b *computed.Computed) bool {
			return a.TextFilled == b.TextFilled && (!a.TextFilled || a.TextFill == b.TextFill)
		},
	}
}

// computedClamp is line-clamp computed: the lines it keeps, or auto, and the
// words beside them.
type computedClamp struct {
	lines      int
	noEllipsis bool
	auto       bool
	legacy     bool
}

func describedLineClamp() describedFlagged[computedClamp, computedClamp] {
	return describedFlagged[computedClamp, computedClamp]{
		resolve: asItIs[computedClamp],
		store: func(c *computed.Computed, clamp computedClamp) {
			c.LineClamp = clamp.lines
			c.NoEllipsis = clamp.noEllipsis
			c.ClampAuto = clamp.auto
			c.ClampLegacy = clamp.legacy
		},
		inherit: func(dst, src *computed.Computed) {
			dst.LineClamp = src.LineClamp
			dst.NoEllipsis = src.NoEllipsis
			dst.ClampAuto = src.ClampAuto
			dst.ClampLegacy = src.ClampLegacy
		},
		anim: anim{kind: discrete},
	}
}

// computedWrap is overflow-wrap computed: whether a word too long for its line
// is cut, and whether that counts in the narrowest width.
type computedWrap struct {
	breakWord, anywhere bool
}

func describedOverflowWrap() describedFlagged[computedWrap, computedWrap] {
	return describedFlagged[computedWrap, computedWrap]{
		resolve: asItIs[computedWrap],
		store: func(c *computed.Computed, wrap computedWrap) {
			c.BreakWord = wrap.breakWord
			c.BreakAnywhere = wrap.anywhere
		},
		inherit: func(dst, src *computed.Computed) {
			dst.BreakWord = src.BreakWord
			dst.BreakAnywhere = src.BreakAnywhere
		},
		anim: anim{kind: discrete},
	}
}

// computedIndent is text-indent computed.
type computedIndent struct {
	length            computed.Length
	hanging, eachLine bool
}

func describedIndent() describedFlagged[specifiedIndent, computedIndent] {
	return describedFlagged[specifiedIndent, computedIndent]{
		resolve: func(x *ctx, s specifiedIndent) computedIndent {
			return computedIndent{
				length:   x.resolveLength(s.length),
				hanging:  s.hanging,
				eachLine: s.eachLine,
			}
		},
		store: func(c *computed.Computed, indent computedIndent) {
			c.TextIndent = indent.length
			c.IndentHanging = indent.hanging
			c.IndentEachLine = indent.eachLine
		},
		inherit: func(dst, src *computed.Computed) {
			dst.TextIndent = src.TextIndent
			dst.IndentHanging = src.IndentHanging
			dst.IndentEachLine = src.IndentEachLine
		},
		anim: indentMoves(),
	}
}

// computedVertical is vertical-align computed: a keyword, or the length it
// raises the box by.
type computedVertical struct {
	align computed.VerticalAlign
	shift computed.Length
}

func describedVerticalAlign() describedFlagged[specifiedVertical, computedVertical] {
	return describedFlagged[specifiedVertical, computedVertical]{
		resolve: func(x *ctx, s specifiedVertical) computedVertical {
			if s.align != computed.AlignLength {
				return computedVertical{align: s.align}
			}

			return computedVertical{align: s.align, shift: x.resolveLength(s.shift)}
		},
		store: storeVertical,
		inherit: func(dst, src *computed.Computed) {
			dst.VerticalAlign = src.VerticalAlign
			dst.VerticalShift = src.VerticalShift
		},
		anim: verticalMoves(),
	}
}

func storeVertical(c *computed.Computed, vertical computedVertical) {
	c.VerticalAlign = vertical.align
	c.VerticalShift = vertical.shift
}

// verticalMoves is how vertical-align interpolates and adds up: two lengths as
// lengths do, a keyword flips.
func verticalMoves() anim {
	lengths := func(a, b *computed.Computed) bool {
		return a.VerticalAlign == computed.AlignLength && b.VerticalAlign == computed.AlignLength
	}

	return anim{
		kind: interpolated,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			if !lengths(a, b) {
				return false
			}

			shift, ok := lerpLength(a.VerticalShift, b.VerticalShift, t, false)
			if ok {
				storeVertical(dst, computedVertical{align: computed.AlignLength, shift: shift})
			}

			return ok
		},
		equal: func(a, b *computed.Computed) bool {
			return a.VerticalAlign == b.VerticalAlign && a.VerticalShift == b.VerticalShift
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			if !lengths(a, b) {
				return false
			}

			shift, ok := addLength(a.VerticalShift, b.VerticalShift)
			if ok {
				storeVertical(dst, computedVertical{align: computed.AlignLength, shift: shift})
			}

			return ok
		},
	}
}

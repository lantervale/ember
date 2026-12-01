package css

import (
	"github.com/lantervale/ember/ui/internal/style"
)

var (
	_ = writes("transform-origin", transformOriginText, always)
	_ = writes("perspective", perspectiveText, always)
	_ = writes("perspective-origin", perspectiveOriginText, always)
)

// withDepth has p, transform-origin's prop, also read its third value,
// the origin's z, and move it as its x and y move.
func withDepth(p prop) prop {
	set, inherit, lerp := p.set, p.inherit, p.anim.lerp
	p.set = func(x *ctx, v []Component) {
		set(x, v)
		x.c.TransformOriginZ = 0
		if len(v) == 3 {
			x.c.TransformOriginZ = x.px(v[2])
		}
	}
	p.inherit = func(dst, src *style.Computed) {
		inherit(dst, src)
		dst.TransformOriginZ = src.TransformOriginZ
	}
	p.anim.lerp = func(dst, a, b *style.Computed, t float32) bool {
		ok := lerp(dst, a, b, t)
		dst.TransformOriginZ = lerpf(a.TransformOriginZ, b.TransformOriginZ, t)
		return ok
	}
	equal := p.anim.equal
	p.anim.equal = func(a, b *style.Computed) bool {
		return equal(a, b) && a.TransformOriginZ == b.TransformOriginZ
	}
	return p
}

// transformOriginText is transform-origin as computed: x and y, then z
// when it is not zero.
func transformOriginText(s *style.Computed) string {
	text := originText(s.TransformOrigin)
	if s.TransformOriginZ == 0 {
		return text
	}
	return text + " " + decimal(s.TransformOriginZ) + "px"
}

func perspectiveOriginText(s *style.Computed) string { return originText(s.PerspectiveOrigin) }

func originText(o style.Size[style.Length]) string {
	return lengthValue(o.Width) + " " + lengthValue(o.Height)
}

// perspectiveText is perspective: none, or its distance in pixels.
func perspectiveText(s *style.Computed) string {
	if s.Perspective.Kind == style.Auto {
		return kwNone
	}
	return lengthValue(s.Perspective)
}

// perspectiveOrigin reads a position of one, two or four values, from the
// box's top-left.
func perspectiveOrigin(x *ctx, v []Component) style.Size[style.Length] {
	at, _ := readPlaceAt(x, v)
	return style.Size[style.Length]{Width: at[0], Height: at[1]}
}

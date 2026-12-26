package gpu

import "github.com/lantervale/ember/internal/draw"

// uiShading is which 2D shader a batch runs: the whole shader, the whole
// shader reading ramps, or the ramp shader alone.
type uiShading uint8

const (
	plainShading uiShading = iota
	gradientShading
	rampShading
)

// shadingOf is the shader batch b runs, drawn into t: the ramp shader for
// a batch of gradients asking nothing else, the whole shader with ramps
// for the other batches holding gradients, without for the rest.
func (r *webgpu2D) shadingOf(b *draw.Batch, t target2D) uiShading {
	if !b.Gradient {
		return plainShading
	}
	if rampOnly(b, t) && !r.wholeShaderOnly {
		return rampShading
	}
	return gradientShading
}

// rampOnly says whether a batch of gradients asks nothing of the whole
// shader but its ramp read: unlit, no rounded clip, cut, mask or mix,
// plain colours drawn over by alpha. A full-window gradient pays the
// whole shader on every pixel; the ramp shader draws the same pixels
// with a fraction of its work.
func rampOnly(b *draw.Batch, t target2D) bool {
	if !b.Gradient || b.Lit || b.Blend != draw.Alpha {
		return false
	}
	if b.Mask != nil || !b.Cut.IsZero() || b.Round.Rect.W > 0 || b.Mix != 0 {
		return false
	}
	return t.exposure == 0 && !t.linear
}

// rampShader is the 2D shader of a batch rampOnly: the shared header,
// the gradient functions, and a fragment that reads the ramp where the
// pixel lies on the gradient's line and writes it as the whole shader
// would, operation for operation, so the two draw the same pixels: a
// white-tinted texel out as the ramp holds it, encoded (#1304), any other
// decoded, tinted and encoded as every image.
func rampShader(repeating bool) string {
	return srgbWGSL + uiHeaderWGSL + gradientFunctions(repeating) + rampFragmentWGSL
}

const rampFragmentWGSL = `
@fragment
fn fs(in: VertexOut) -> @location(0) vec4f {
	let bits = u32(in.shape.x + 0.5);
	let kind = bits & 15u;
	let slot = bits >> 4u;
	let uv = rampAt(slot, gradientAt(kind, in.uv, in.shape), in.extra);
	var t = image(slot, uv);
	// a white tint within half a level, as interpolation hands it over
	let white = all(abs(in.color.rgb - vec3f(1.0)) < vec3f(1.0 / 512.0));
	if (white && ((u.targets >> slot) & 1u) == 1u) {
		var enc = vec3f(0.0);
		if (t.a > 0.0) { enc = t.rgb / t.a; }
		return vec4f(enc, in.color.a * t.a);
	}
	if (((u.targets >> slot) & 1u) == 1u) {
		if (t.a > 0.0) { t = vec4f(srgbDecode(t.rgb / t.a), t.a); } else { t = vec4f(0.0); }
	} else {
		if (t.a > 0.0) { t = vec4f(srgbDecode(srgbEncode(t.rgb) / t.a), t.a); } else { t = vec4f(0.0); }
	}
	let c = in.color * t;
	return vec4f(srgbEncode(c.rgb), c.a);
}
`

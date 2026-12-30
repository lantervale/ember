package gpu

import "strings"

// uiShader is the 2D shader, reading the light picture alone or, shaded,
// the light picture each vertex's occluder groups pick: the window's
// lists drew something ShadedBy fewer groups. With gradients it reads
// their ramps too, for the batches holding one (Batch.Gradient); without,
// the pixels of every other batch run it lighter; the repeating kinds
// are in it only for a batch holding one (Batch.Repeating).
func uiShader(shaded, gradients, repeating bool) string {
	light := plainLightWGSL
	if shaded {
		light = shadedLightWGSL
	}
	src := strings.Replace(uiWGSL, "{{light}}", light, 1)
	parts := map[string]string{
		"{{gradientFunctions}}": gradientFunctions(repeating),
		"{{gradientKinds}}":     " || kind >= 10u",
		"{{gradientVars}}":      gradientVarsWGSL,
		"{{gradientRead}}":      gradientReadWGSL,
		"{{gradientSkip}}":      "if (!encoded) ",
		"{{gradientOut}}":       gradientOutWGSL,
	}
	for mark, part := range parts {
		if !gradients {
			part = ""
		}
		src = strings.Replace(src, mark, part, 1)
	}
	return src
}

// gradientVarsWGSL holds a gradient pixel's colour as its ramp stores it,
// encoded and straight, for gradientOutWGSL to write out as it is: the
// ramp blends its stops in encoded sRGB, as Chrome does, so decoding the
// texel to blend and encoding it back would only cost, six pow a pixel.
const gradientVarsWGSL = `	var encoded = false;
	var enc = vec3f(0.0);
`

// gradientOutWGSL writes a gradient pixel's encoded colour out, where the
// others encode theirs: only where the pixel is drawn as the ramp holds
// it, a white tint, no backdrop mix, no light and no HDR, else the
// pixel went the way of every image.
const gradientOutWGSL = `if (encoded) {
		rgb = enc;
	} else `

// repeatingKindsWGSL is the repeating kinds' way through gradientAt
// (kinds 13 to 15): the ramp, one period long, read round and round, a
// conic one's over its length in turns (shape.z). Spliced in only for a
// batch holding one (gradientFunctions), so every other gradient pixel
// runs the plain text.
const repeatingKindsWGSL = `	if (kind == 13u) {
		return fract(dot(p, shape.yz));
	}
	if (kind == 14u) {
		return fract(length(p * shape.yz) * shape.w);
	}
	if (kind == 15u) {
		return fract(fract((atan2(p.x, -p.y) - shape.y) / 6.2831853) * shape.z);
	}
`

// gradientFunctions is gradientFunctionsWGSL, with the repeating kinds
// where a batch holds one and without them, to the letter, where none.
func gradientFunctions(repeating bool) string {
	kinds := ""
	if repeating {
		kinds = repeatingKindsWGSL
	}

	return strings.Replace(gradientFunctionsWGSL, "{{repeatingKinds}}", kinds, 1)
}

// gradientFunctionsWGSL places a gradient's pixel on its line and reads
// its ramp there.
const gradientFunctionsWGSL = `
// gradientAt is how far along its line a gradient's pixel p, in the
// gradient's space, lies, 0 at the first texel of its ramp and 1 at the
// last: a linear gradient's projection on its line (shape.yz the
// direction over the length), a radial one's distance from the centre in
// radii (shape.yz the radii's inverses, shape.w one over the reach), a
// conic one's turn from its angle (shape.y), 0 up and clockwise.
fn gradientAt(kind: u32, p: vec2f, shape: vec4f) -> f32 {
	if (kind == 10u) {
		return dot(p, shape.yz);
	}
	if (kind == 11u) {
		return length(p * shape.yz) * shape.w;
	}
{{repeatingKinds}}	return fract((atan2(p.x, -p.y) - shape.y) / 6.2831853);
}

// rampAt is where a ramp width texels long is read at along its line, 0
// its first texel's centre and 1 its last's: between two texels, or, where
// its second row marks a hard stop between them (an opaque texel, the
// stop's place in red and green), at the one on the pixel's side of it. A
// negative width is a ramp of one row, with no hard stop to look for.
fn rampAt(slot: u32, along: f32, width: f32) -> vec2f {
	let w = abs(width);
	let x = clamp(along, 0.0, 1.0) * (w - 1.0);
	let texel = min(floor(x), w - 2.0);
	var past = x - texel;
	if (width > 0.0) {
		let hard = image(slot, vec2f((texel + 0.5) / w, 0.75));
		if (hard.a > 0.5) {
			past = step((hard.r * 256.0 + hard.g) / 257.0, past);
		}
	}
	return vec2f((texel + past + 0.5) / w, 0.25);
}
`

// gradientReadWGSL is the image branch of a gradient: its ramp read where
// its line lies under the pixel, and, drawn as the ramp holds it, the
// texel's straight colour kept encoded for gradientOutWGSL, its alpha
// taken into the pixel's, the texel's decode left to the pixels that
// need it.
const gradientReadWGSL = `if (kind >= 10u) {
			uv = rampAt(slot, gradientAt(kind, in.uv, in.shape), in.extra);
			// a white tint within half a level, as interpolation hands it over
			let white = all(abs(in.color.rgb - vec3f(1.0)) < vec3f(1.0 / 512.0));
			let asHeld = white && u.backU.w < 0.5 && in.lightSpread.x == 0.0 && u.hdr < 0.5;
			if (asHeld && ((u.targets >> slot) & 1u) == 1u) {
				let t = image(slot, uv);
				if (t.a > 0.0) { enc = t.rgb / t.a; }
				c.a *= t.a;
				encoded = true;
			}
		} else `

// plainLightWGSL reads the light picture alone.
const plainLightWGSL = `	// lightSpread says how the light is read: (0, 0) not at all, x −1 at
	// lightUV, else round it, all four sides and corners, or the sides but
	// the top when y is negative.
	let spread = in.lightSpread;
	var light = textureSampleLevel(lightPicture, lightSampler, in.lightUV, 0.0).rgb;
	if (spread.x > 0.0) {
		let s = vec2f(spread.x, abs(spread.y));
		light = max(max(textureSampleLevel(lightPicture, lightSampler, in.lightUV + vec2f(s.x, 0.0), 0.0).rgb,
			textureSampleLevel(lightPicture, lightSampler, in.lightUV - vec2f(s.x, 0.0), 0.0).rgb),
			textureSampleLevel(lightPicture, lightSampler, in.lightUV + vec2f(0.0, s.y), 0.0).rgb);
		if (spread.y > 0.0) {
			light = max(max(light, textureSampleLevel(lightPicture, lightSampler, in.lightUV - vec2f(0.0, s.y), 0.0).rgb),
				max(max(textureSampleLevel(lightPicture, lightSampler, in.lightUV + s, 0.0).rgb,
					textureSampleLevel(lightPicture, lightSampler, in.lightUV - s, 0.0).rgb),
					max(textureSampleLevel(lightPicture, lightSampler, in.lightUV + vec2f(s.x, -s.y), 0.0).rgb,
						textureSampleLevel(lightPicture, lightSampler, in.lightUV + vec2f(-s.x, s.y), 0.0).rgb)));
		}
	}
`

// shadedLightWGSL reads the light picture the vertex's groups pick.
const shadedLightWGSL = `	// lightSpread says how the light is read: (0, 0) not at all, x −1 − k
	// at lightUV, else round it by x − 2k, all four sides and corners, or
	// the sides but the top when y is negative; k is the occluder groups
	// left out, which picks the light picture.
	let spread = in.lightSpread;
	var left = 0.0;
	var sx = spread.x;
	if (spread.x < 0.0) {
		left = round(-spread.x - 1.0);
	} else if (spread.x > 0.0) {
		left = floor(spread.x / 2.0);
		sx = spread.x - 2.0 * left;
	}
	let k = u32(left) & 127u;
	let picture = u32(shadeMap[k / 4u][k % 4u] + 0.5);
	var light = lightAt(picture, in.lightUV);
	if (spread.x > 0.0) {
		let s = vec2f(sx, abs(spread.y));
		light = max(max(lightAt(picture, in.lightUV + vec2f(s.x, 0.0)), lightAt(picture, in.lightUV - vec2f(s.x, 0.0))),
			lightAt(picture, in.lightUV + vec2f(0.0, s.y)));
		if (spread.y > 0.0) {
			light = max(max(light, lightAt(picture, in.lightUV - vec2f(0.0, s.y))),
				max(max(lightAt(picture, in.lightUV + s), lightAt(picture, in.lightUV - s)),
					max(lightAt(picture, in.lightUV + vec2f(s.x, -s.y)), lightAt(picture, in.lightUV + vec2f(-s.x, s.y)))));
		}
	}
`

// uiHeaderWGSL is what every 2D shader shares: the batch's uniforms, its
// textures, the vertex and how an image is read by its slot.
const uiHeaderWGSL = `
struct Draw {
	screen: vec2f,
	scale: f32,
	time: f32,
	hdr: f32,
	exposure: f32,
	masked: f32,
	blend: f32,
	// targets has bit n set when the batch's image n holds encoded,
	// premultiplied colour (a pass's target, a glow, an Encoded texture),
	// decoded after filtering.
	targets: u32,
	// maskInRed is 1 when the batch's mask is a coverage, one channel, and 0
	// when it is the alpha of a picture.
	maskInRed: u32,
	// offset moves every vertex, in points: where a recording drawn from
	// the buffers kept of it is placed (decision 0286).
	offset: vec2f,
	// round is the batch's rounded clip in points (x, y, w, h), zero w for
	// none, and radii its corners' radii: top-left, top-right,
	// bottom-right, bottom-left (decision 0058).
	round: vec4f,
	radii: vec4f,
	// cutU and cutV take a point to the UV of the batch's cut, a mask
	// whose alpha it shows through, bound as mask; cutU.w is 0 for none
	// (decision 0119).
	cutU: vec4f,
	cutV: vec4f,
	// backU and backV take a point to the UV of the batch's backdrop, its
	// image 1, which its picture's colours mix with by backU.w's mode, 0
	// for none (decision 0130).
	backU: vec4f,
	backV: vec4f,
	// roundU and roundV take a point to the rounded clip's own space when
	// roundU.w, how many points one of its units spans, is above 0: a clip
	// turned or skewed with what it cuts (decision 0216).
	roundU: vec4f,
	roundV: vec4f,
};

@group(0) @binding(0) var<uniform> u: Draw;

@group(1) @binding(0) var atlas: texture_2d<f32>;
@group(1) @binding(1) var mask: texture_2d<f32>;
@group(1) @binding(2) var image0: texture_2d<f32>;
@group(1) @binding(3) var image1: texture_2d<f32>;
@group(1) @binding(4) var image2: texture_2d<f32>;
@group(1) @binding(5) var image3: texture_2d<f32>;
@group(1) @binding(6) var image4: texture_2d<f32>;
@group(1) @binding(7) var image5: texture_2d<f32>;
@group(1) @binding(8) var image6: texture_2d<f32>;
@group(1) @binding(9) var image7: texture_2d<f32>;
@group(1) @binding(10) var atlasSampler: sampler;
@group(1) @binding(11) var maskSampler: sampler;
@group(1) @binding(12) var sampler0: sampler;
@group(1) @binding(13) var sampler1: sampler;
@group(1) @binding(14) var sampler2: sampler;
@group(1) @binding(15) var sampler3: sampler;
@group(1) @binding(16) var sampler4: sampler;
@group(1) @binding(17) var sampler5: sampler;
@group(1) @binding(18) var sampler6: sampler;
@group(1) @binding(19) var sampler7: sampler;

struct VertexOut {
	@builtin(position) pos: vec4f,
	@location(0) uv: vec2f,
	@location(1) color: vec4f,
	@location(2) @interpolate(flat) shape: vec4f,
	@location(3) @interpolate(flat) extra: f32,
	@location(4) lightUV: vec2f,
	@location(5) @interpolate(flat) lightSpread: vec2f,
};

@vertex
fn vs(@location(0) pos: vec2f, @location(1) uv: vec2f, @location(2) color: vec4f, @location(3) shape: vec4f,
	@location(4) extra: f32, @location(5) lightUV: vec2f, @location(6) lightSpread: vec2f) -> VertexOut {
	var out: VertexOut;
	let p = (pos + u.offset) / u.screen * 2.0 - 1.0;
	out.pos = vec4f(p.x, -p.y, 0.0, 1.0);
	out.uv = uv;
	out.color = color;
	out.shape = shape;
	out.extra = extra;
	out.lightUV = lightUV;
	out.lightSpread = lightSpread;
	return out;
}

fn image(slot: u32, uv: vec2f) -> vec4f {
	switch slot {
		case 0u: { return textureSampleLevel(image0, sampler0, uv, 0.0); }
		case 1u: { return textureSampleLevel(image1, sampler1, uv, 0.0); }
		case 2u: { return textureSampleLevel(image2, sampler2, uv, 0.0); }
		case 3u: { return textureSampleLevel(image3, sampler3, uv, 0.0); }
		case 4u: { return textureSampleLevel(image4, sampler4, uv, 0.0); }
		case 5u: { return textureSampleLevel(image5, sampler5, uv, 0.0); }
		case 6u: { return textureSampleLevel(image6, sampler6, uv, 0.0); }
		default: { return textureSampleLevel(image7, sampler7, uv, 0.0); }
	}
}
`

// uiWGSL draws the 2D lists: shapes, images, masks and blends, the
// colours written in sRGB (decision 0050). Samples are taken at level 0 everywhere,
// as the branches on a vertex's kind aren't uniform control flow.
const uiWGSL = srgbWGSL + uiHeaderWGSL + `
// lightPicture is the window's light picture, white when nothing lights it;
// shaded1 to 4 are those of drawings ShadedBy fewer occluder groups or
// lit by fewer lights (Affects), and shadeMap says which of them each key
// reads, 0 for lightPicture.
@group(2) @binding(0) var lightPicture: texture_2d<f32>;
@group(2) @binding(1) var lightSampler: sampler;
@group(2) @binding(2) var shaded1: texture_2d<f32>;
@group(2) @binding(3) var shaded2: texture_2d<f32>;
@group(2) @binding(4) var shaded3: texture_2d<f32>;
@group(2) @binding(5) var<uniform> shadeMap: array<vec4f, 32>;
@group(2) @binding(6) var shaded4: texture_2d<f32>;
// exposure.x scales the light read, the camera's Exposure.
@group(2) @binding(7) var<uniform> exposure: vec4f;

fn lightAt(picture: u32, uv: vec2f) -> vec3f {
	switch picture {
		case 1u: { return textureSampleLevel(shaded1, lightSampler, uv, 0.0).rgb; }
		case 2u: { return textureSampleLevel(shaded2, lightSampler, uv, 0.0).rgb; }
		case 3u: { return textureSampleLevel(shaded3, lightSampler, uv, 0.0).rgb; }
		case 4u: { return textureSampleLevel(shaded4, lightSampler, uv, 0.0).rgb; }
		default: { return textureSampleLevel(lightPicture, lightSampler, uv, 0.0).rgb; }
	}
}

fn acesInverse(y: vec3f) -> vec3f {
	let a = 2.43 * y - 2.51;
	let b = 0.59 * y - 0.03;
	let c = 0.14 * y;
	return (-b - sqrt(b * b - 4.0 * a * c)) / (2.0 * a);
}

fn roundRect(p: vec2f, hs: vec2f, radius: f32) -> f32 {
	let r = min(radius, min(hs.x, hs.y));
	let q = abs(p) - (hs - r);
	return length(max(q, vec2f(0.0))) + min(max(q.x, q.y), 0.0) - r;
}

fn cover(d: f32) -> f32 { return clamp(0.5 - d * u.scale, 0.0, 1.0); }

// roundedClip is how much of the pixel at pos the batch's rounded clip
// leaves: its corner's radius picked by the quadrant pos is in. pos is in
// pixels and scale is x's points-to-pixels; passes scale both axes alike.
fn roundedClip(pos: vec2f) -> f32 {
	let h = u.round.zw * 0.5;
	var p = pos / u.scale;
	var k = 1.0;
	if (u.roundU.w > 0.0) {
		p = vec2f(dot(u.roundU.xyz, vec3f(p, 1.0)), dot(u.roundV.xyz, vec3f(p, 1.0)));
		k = u.roundU.w;
	}
	let q = p - (u.round.xy + h);
	var r = u.radii.x;
	if (q.x >= 0.0) {
		if (q.y >= 0.0) { r = u.radii.z; } else { r = u.radii.y; }
	} else if (q.y >= 0.0) {
		r = u.radii.w;
	}
	return cover(roundRect(q, h, r) * k);
}

// masking is what the batch's mask is at uv.
fn masking(uv: vec2f) -> f32 {
	let t = textureSampleLevel(mask, maskSampler, uv, 0.0);
	return select(t.a, t.r, u.maskInRed == 1u);
}

// cut is how much of the pixel at pos the batch's mask leaves: none
// outside it, or all when it is inverted.
fn cut(pos: vec2f) -> f32 {
	let p = vec3f(pos / u.scale, 1.0);
	let uv = vec2f(dot(u.cutU.xyz, p), dot(u.cutV.xyz, p));
	var a = masking(uv);
	if (any(uv < vec2f(0.0)) || any(uv > vec2f(1.0))) {
		a = 0.0;
	}
	if (u.cutV.w > 0.5) {
		return 1.0 - a;
	}
	return a;
}

fn orb(p: vec2f, R: f32, fill: f32, liquid: vec3f) -> vec4f {
	let d = length(p) - R;
	let a = cover(d);
	let surface = R - 2.0 * R * fill
		+ sin(p.x / R * 5.0 + u.time * 2.3) * R * 0.035
		+ sin(p.x / R * 9.0 - u.time * 3.1) * R * 0.02;
	let inLiquid = clamp((p.y - surface) * u.scale + 0.5, 0.0, 1.0);
	let depth = clamp((p.y + R) / (2.0 * R), 0.0, 1.0);
	let swirl = 0.5 + 0.5 * sin(p.x / R * 6.0 + p.y / R * 4.0 + u.time * 1.3);
	let lc = liquid * (0.55 + 0.6 * depth) * (0.85 + 0.3 * swirl);
	let glass = vec3f(0.015, 0.012, 0.012);
	var c = mix(glass, lc, inLiquid);
	let edge = smoothstep(R * 0.55, R, length(p));
	c *= 1.0 - edge * 0.65;
	let hp = (p - vec2f(-0.32, -0.42) * R) / (R * vec2f(0.42, 0.26));
	c += vec3f(1.0) * pow(max(1.0 - dot(hp, hp), 0.0), 2.0) * 0.55;
	return vec4f(c, a);
}

fn lum(c: vec3f) -> f32 { return dot(c, vec3f(0.3, 0.59, 0.11)); }

fn clipColor(c: vec3f) -> vec3f {
	let l = lum(c);
	let n = min(c.r, min(c.g, c.b));
	let x = max(c.r, max(c.g, c.b));
	var o = c;
	if (n < 0.0) { o = l + (o - l) * l / (l - n); }
	if (x > 1.0) { o = l + (o - l) * (1.0 - l) / (x - l); }
	return o;
}

fn setLum(c: vec3f, l: f32) -> vec3f { return clipColor(c + (l - lum(c))); }

fn sat(c: vec3f) -> f32 { return max(c.r, max(c.g, c.b)) - min(c.r, min(c.g, c.b)); }

fn setSat(c: vec3f, s: f32) -> vec3f {
	let n = min(c.r, min(c.g, c.b));
	let x = max(c.r, max(c.g, c.b));
	if (x > n) { return (c - n) * s / (x - n); }
	return vec3f(0.0);
}

fn hardLight(b: vec3f, s: vec3f) -> vec3f {
	return select(b + (2.0 * s - 1.0) - b * (2.0 * s - 1.0), b * 2.0 * s, s <= vec3f(0.5));
}

fn softLight(b: vec3f, s: vec3f) -> vec3f {
	let d = select(sqrt(b), ((16.0 * b - 12.0) * b + 4.0) * b, b <= vec3f(0.25));
	return select(b + (2.0 * s - 1.0) * (d - b), b - (1.0 - 2.0 * s) * b * (1.0 - b), s <= vec3f(0.5));
}

fn dodge(b: vec3f, s: vec3f) -> vec3f {
	let d = select(min(vec3f(1.0), b / max(1.0 - s, vec3f(1e-6))), vec3f(1.0), s >= vec3f(1.0));
	return select(d, vec3f(0.0), b <= vec3f(0.0));
}

fn burn(b: vec3f, s: vec3f) -> vec3f {
	let d = select(1.0 - min(vec3f(1.0), (1.0 - b) / max(s, vec3f(1e-6))), vec3f(0.0), s <= vec3f(0.0));
	return select(d, vec3f(1.0), b >= vec3f(1.0));
}

// blended is B(b, s) of the Compositing spec's mode m, for a backdrop
// colour b and a source colour s, unpremultiplied.
fn blended(m: u32, b: vec3f, s: vec3f) -> vec3f {
	switch m {
		case 1u: { return b * s; }
		case 2u: { return b + s - b * s; }
		case 3u: { return hardLight(s, b); }
		case 4u: { return min(b, s); }
		case 5u: { return max(b, s); }
		case 6u: { return dodge(b, s); }
		case 7u: { return burn(b, s); }
		case 8u: { return hardLight(b, s); }
		case 9u: { return softLight(b, s); }
		case 10u: { return abs(b - s); }
		case 11u: { return b + s - 2.0 * b * s; }
		case 12u: { return setLum(setSat(s, sat(b)), lum(b)); }
		case 13u: { return setLum(setSat(b, sat(s)), lum(b)); }
		case 14u: { return setLum(s, lum(b)); }
		case 15u: { return setLum(b, lum(s)); }
		default: { return s; }
	}
}

// mixed is t, a premultiplied colour of the picture at pos, mixed with
// the backdrop under it: where the backdrop's alpha is ab, the source's
// colour is (1 − ab)·s + ab·B(b, s), as Chrome mixes colours encoded.
fn mixed(t: vec4f, pos: vec2f) -> vec4f {
	if (t.a <= 0.0) {
		return t;
	}
	let p = vec3f(pos / u.scale, 1.0);
	let uv = vec2f(dot(u.backU.xyz, p), dot(u.backV.xyz, p));
	var b = image(1u, uv);
	if (any(uv < vec2f(0.0)) || any(uv > vec2f(1.0)) || b.a <= 0.0) {
		return t;
	}
	let mode = u32(u.backU.w + 0.5);
	if (mode == 16u) {
		// plus-lighter: the sum, drawn over the backdrop as the colour and
		// alpha that make it
		let a = min(1.0, t.a + b.a);
		let k = select((a - b.a) / (1.0 - b.a), 1.0, b.a >= 1.0);
		return vec4f(min(vec3f(1.0), t.rgb + b.rgb) - (1.0 - k) * b.rgb, k);
	}
	let s = t.rgb / t.a;
	let m = clamp(blended(u32(u.backU.w + 0.5), b.rgb / b.a, s), vec3f(0.0), vec3f(1.0));
	return vec4f(((1.0 - b.a) * s + b.a * m) * t.a, t.a);
}

{{gradientFunctions}}
@fragment
fn fs(in: VertexOut) -> @location(0) vec4f {
	let bits = u32(in.shape.x + 0.5);
	let kind = bits & 15u;
	let slot = bits >> 4u;
	var c = in.color;
	let hs = in.shape.yz;
	// how far the UV moves a pixel right and down, taken here in uniform
	// control flow for a smooth image's edges
	let uvX = dpdx(in.uv);
	let uvY = dpdy(in.uv);
{{gradientVars}}	if (kind == 1u) {
		c.a *= textureSampleLevel(atlas, atlasSampler, in.uv / vec2f(textureDimensions(atlas)), 0.0).r;
	} else if (kind == 2u) {
		c.a *= cover(roundRect(in.uv, hs, in.shape.w));
	} else if (kind == 3u) {
		c = orb(in.uv, hs.x, in.shape.w, in.color.rgb);
	} else if (kind == 4u) {
		let t = in.shape.w;
		c.a *= cover(abs(length(in.uv) - (hs.x - t * 0.5)) - t * 0.5);
	} else if (kind == 6u || kind == 8u || kind == 9u{{gradientKinds}}) {
		var uv = in.uv;
		var edge = 1.0;
		{{gradientRead}}if (kind == 9u) {
			// a region of its picture, a tile or a frame of a sheet: read
			// only half a texel inside its bounds, never its neighbours
			uv = clamp(uv, in.shape.yz, vec2f(in.shape.w, in.extra));
		} else if (kind == 8u) {
			// a smooth image: each pixel covered by its distance, in pixels,
			// to the four edges of its UV's bounds, read at the nearest point
			// inside them
			let lo = in.shape.yz;
			let hi = vec2f(in.shape.w, in.extra);
			// in pixels, an edge left level or upright on the screen, as a
			// skew leaves two, covers whole pixels as a square quad's does
			let su = vec2f(uvX.x, uvY.x);
			let sv = vec2f(uvX.y, uvY.y);
			let px = 1.0 / max(vec2f(length(su), length(sv)), vec2f(1e-9));
			let level = vec2f(f32(min(abs(su.x), abs(su.y)) <= 1e-4 * length(su)),
				f32(min(abs(sv.x), abs(sv.y)) <= 1e-4 * length(sv)));
			let ramp = mix(vec2f(1.0), vec2f(1e6), level);
			let a = clamp((uv - lo) * px * ramp + 0.5, vec2f(0.0), vec2f(1.0));
			let b = clamp((hi - uv) * px * ramp + 0.5, vec2f(0.0), vec2f(1.0));
			edge = a.x * a.y * b.x * b.y;
			uv = clamp(uv, lo, hi);
		}
		var t = vec4f(1.0);
		{{gradientSkip}}{
			t = image(slot, uv);
			if (u.backU.w > 0.5) {
				t = mixed(t, in.pos.xy);
			}
			if (((u.targets >> slot) & 1u) == 1u) {
				if (t.a > 0.0) { t = vec4f(srgbDecode(t.rgb / t.a), t.a); } else { t = vec4f(0.0); }
			} else {
				if (t.a > 0.0) { t = vec4f(srgbDecode(srgbEncode(t.rgb) / t.a), t.a); } else { t = vec4f(0.0); }
			}
		}
		c *= t;
		c.a *= edge;
		if (u.masked > 0.5) {
			c.a *= masking(uv);
		}
	} else if (kind == 7u) {
		let d = roundRect(in.uv, hs, in.shape.w);
		let k = 1.0 - clamp(d / in.extra, 0.0, 1.0);
		if (d > 0.0) { c.a *= k * k; } else { c.a = 0.0; }
	} else if (kind == 5u) {
		let t = in.extra;
		let outer = roundRect(in.uv, hs, in.shape.w);
		let inner = roundRect(in.uv, hs - t, max(in.shape.w - t, 0.0));
		c.a *= cover(max(outer, -inner));
	}
	if (u.round.z > 0.0) {
		c.a *= roundedClip(in.pos.xy);
	}
	if (u.cutU.w > 0.5) {
		c.a *= cut(in.pos.xy);
	}
{{light}}	if (spread.x != 0.0) {
		c = vec4f(c.rgb * min(light * exposure.x, vec3f(1.0)), c.a);
	}
	var rgb: vec3f;
	{{gradientOut}}if (u.hdr > 1.5) {
		rgb = c.rgb;
	} else if (u.hdr > 0.5) {
		rgb = acesInverse(min(max(c.rgb, vec3f(0.0)), vec3f(0.999))) / u.exposure;
	} else {
		rgb = srgbEncode(c.rgb);
	}
	if (u.blend > 4.5 && u.blend < 5.5) {
		return vec4f(rgb, c.a);
	}
	if (u.blend > 2.5) {
		return vec4f(rgb * c.a, c.a);
	} else if (u.blend > 1.5) {
		return vec4f(mix(vec3f(1.0), rgb, c.a), c.a);
	}
	return vec4f(rgb, c.a);
}
`

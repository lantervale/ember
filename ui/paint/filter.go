package paint

import (
	"fmt"
	"math"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/fx"
)

// Pictures is a Surface that draws a part apart, as one picture, shows
// it through effects and cuts by its alpha: *twod.Canvas is one. On a
// Surface that isn't, filters and masks are not drawn.
type Pictures interface {
	BeginPicture()
	EndPicture(margin float32) *twod.Picture
	DrawPicture(p *twod.Picture, effects ...*render.Effect)
	SumPicture(p *twod.Picture, effects ...*render.Effect)
	CropPicture(p *twod.Picture, part geom.Rect) *twod.Picture
	PushClipPicture(p *twod.Picture, opts ...twod.MaskOption)
	DrawPictureOver(p, backdrop *twod.Picture, m twod.Mix, effects ...*render.Effect)
	Effect(shader string) *render.Effect
}

// The filters' shaders read and write premultiplied colours in sRGB, as
// Chrome filters them.
const (
	// matrixShader multiplies a colour, unpremultiplied, by a 4×5 matrix:
	// one row each for red, green, blue and alpha, and the offsets.
	matrixShader = `fn effect(vUV: vec2f) -> vec4f {
	let c = color(vUV);
	if (c.a <= 0.0) {
		return vec4f(0.0);
	}
	let u = vec4f(c.rgb / c.a, c.a);
	let o = clamp(vec4f(dot(uR, u), dot(uG, u), dot(uB, u), dot(uA, u)) + uO, vec4f(0.0), vec4f(1.0));
	return vec4f(o.rgb * o.a, o.a);
}`
	// blurShader blurs along uStep, a pixel of the picture one way, by a
	// Gaussian of deviation uSigma pixels; past the picture is clear.
	blurShader = `fn sampled(uv: vec2f) -> vec4f {
	if (any(uv < vec2f(0.0)) || any(uv > vec2f(1.0))) {
		return vec4f(0.0);
	}
	return color(uv);
}

fn effect(vUV: vec2f) -> vec4f {
	let r = min(i32(ceil(uSigma * 3.0)), 512);
	if (r < 1) {
		return color(vUV);
	}
	let step = uStep / uSize;
	var sum = vec4f(0.0);
	var weight = 0.0;
	for (var i = -r; i <= r; i++) {
		let x = f32(i);
		let k = exp(-x * x / (2.0 * uSigma * uSigma));
		sum += sampled(vUV + step * x) * k;
		weight += k;
	}
	return sum / weight;
}`
	// shadowShader is the picture's alpha moved by uOffset pixels in the
	// premultiplied colour uShadow.
	shadowShader = `fn effect(vUV: vec2f) -> vec4f {
	let uv = vUV - uOffset / uSize;
	if (any(uv < vec2f(0.0)) || any(uv > vec2f(1.0))) {
		return vec4f(0.0);
	}
	return uShadow * color(uv).a;
}`
)

// filtering is a filtered element's pictures being drawn: the filters,
// how many pictures are open round its content, and the clips its
// content is drawn above.
type filtering struct {
	on      Pictures
	filters []computed.Filter
	open    int
	floor   *clip
	spread  float32
	// graphs are the filter elements the filters name, by their index,
	// read for the element's border box at at, size large.
	graphs   []*fx.Graph
	at, size geom.Vec2
}

// beginFilters opens the pictures st's filters draw an element in, its
// content's and one round it for each drop shadow other filters follow,
// none when the surface draws no pictures or a scan is walking.
func (p *painter) beginFilters(e entry, st *computed.Computed) *filtering {
	on, ok := p.s.(Pictures)
	if !ok || len(st.Filters) == 0 || p.probing {
		return nil
	}
	unname := p.because("filter")
	defer unname()
	p.boxInPicture(e.b, e.at)
	f := &filtering{on: on, filters: st.Filters, floor: p.floor, spread: p.spread}
	if urlFilters(st.Filters) {
		graphs, found := p.graphs(e, st)
		if !found {
			return nil
		}
		f.graphs, f.at, f.size = graphs, e.at, e.b.Size
		p.use(nil)
		on.BeginPicture()
		p.pictures++
		p.floor, p.spread = e.clip, p.spread+graphReach(st.Filters, graphs, 0, e.b.Size)
		return f
	}
	pictures := picturesFor(st.Filters)
	f.open = pictures - 1
	p.use(nil)
	for range pictures {
		on.BeginPicture()
	}
	p.pictures += pictures
	p.floor, p.spread = e.clip, p.spread+filterReach(st.Filters)
	return f
}

// endFilters shows what f's pictures hold through its filters, in order,
// in the clip c.
func (p *painter) endFilters(f *filtering, c *clip) {
	if f == nil {
		return
	}
	unname := p.because("filter")
	defer unname()
	p.use(nil)
	p.floor, p.spread = f.floor, f.spread
	p.pictures -= f.open + 1
	if f.graphs != nil {
		p.endGraphs(f, c)
		return
	}
	p.showFiltered(f.on, f.filters, p.s.Transform(), func() { p.use(c) })
}

// picturesFor is how many pictures, one in the other, what filters filter
// is drawn in: its own and one round it for each drop shadow other filters
// follow.
func picturesFor(filters []computed.Filter) int {
	pictures := 1
	for i, fl := range filters {
		if fl.Kind == computed.DropShadow && i < len(filters)-1 {
			pictures++
		}
	}

	return pictures
}

// showFiltered ends the pictures begun for filters (picturesFor), drawn
// under xf, and shows what they hold through them, in order: each drop
// shadow under the picture so far, into the picture round it when more
// filters follow. outside is called before what is drawn out of them all.
func (p *painter) showFiltered(on Pictures, filters []computed.Filter, xf geom.Transform2D, outside func()) {
	scale := float32(math.Sqrt(math.Abs(float64(xf.X.X*xf.Y.Y - xf.X.Y*xf.Y.X))))
	from := 0
	pic := on.EndPicture(segmentReach(filters, from) * scale)
	show := func(pic *twod.Picture, fx []*render.Effect, last bool) {
		if last {
			outside()
		}
		on.DrawPicture(pic, fx...)
	}
	var pending []*render.Effect
	for i, fl := range filters {
		if fl.Kind != computed.DropShadow {
			pending = p.filterEffects(on, pending, fl, xf)
			continue
		}
		last := i == len(filters)-1
		show(pic, p.filterEffects(on, pending, fl, xf), last)
		show(pic, pending, last)
		pending = nil
		if !last {
			from = i + 1
			pic = on.EndPicture(segmentReach(filters, from) * scale)
		}
	}
	if len(filters) > 0 && filters[len(filters)-1].Kind != computed.DropShadow {
		show(pic, pending, true)
	}
}

// segmentReach is how far, in the element's points, the filters from
// from up to the next drop shadow, it included, draw past what they
// filter.
func segmentReach(filters []computed.Filter, from int) float32 {
	for i := from; i < len(filters); i++ {
		if filters[i].Kind == computed.DropShadow {
			return filterReach(filters[from : i+1])
		}
	}
	return filterReach(filters[from:])
}

// filterReach is how far, in the element's points, filters draw past
// what they filter: three deviations of each blur, and each drop shadow's
// offset and blur.
func filterReach(filters []computed.Filter) float32 {
	var d float32
	for _, f := range filters {
		switch f.Kind {
		case computed.Blur:
			d += 3 * f.Amount
		case computed.DropShadow:
			d += max(abs(f.Shadow.X), abs(f.Shadow.Y)) + 1.5*f.Shadow.Blur
		case computed.Brightness, computed.Contrast, computed.Grayscale, computed.HueRotate, computed.Invert,
			computed.OpacityFilter,
			computed.Saturate, computed.Sepia, computed.FilterURL:
		}
	}
	return d
}

// filterInk is r, what an element of size and its content draw, as
// filters leave it: grown by each blur, joined by each drop shadow and
// by the default region of a filter element, a tenth of size round it.
func filterInk(r geom.Rect, filters []computed.Filter, size geom.Vec2) geom.Rect {
	for _, f := range filters {
		switch f.Kind {
		case computed.Blur:
			r = grow(r, 3*f.Amount)
		case computed.DropShadow:
			s := grow(geom.Rect{X: r.X + f.Shadow.X, Y: r.Y + f.Shadow.Y, W: r.W, H: r.H}, 1.5*f.Shadow.Blur)
			r = union(r, s)
		case computed.FilterURL:
			r = union(r, geom.Rect{X: -0.1 * size.X, Y: -0.1 * size.Y, W: 1.2 * size.X, H: 1.2 * size.Y})
		case computed.Brightness, computed.Contrast, computed.Grayscale, computed.HueRotate, computed.Invert,
			computed.OpacityFilter,
			computed.Saturate, computed.Sepia:
		}
	}
	return r
}

// filterEffects appends to fx the effects that draw f under xf, the
// element's transform, in the surface's pixels.
func (p *painter) filterEffects(
	on Pictures, fx []*render.Effect, f computed.Filter, xf geom.Transform2D,
) []*render.Effect {
	scale := p.scale
	if scale <= 0 {
		scale = 1
	}
	pixels := scale * float32(math.Sqrt(math.Abs(float64(xf.X.X*xf.Y.Y-xf.X.Y*xf.Y.X))))
	switch f.Kind {
	case computed.Blur:
		return blurEffects(on, fx, f.Amount*pixels)
	case computed.DropShadow:
		e := on.Effect(shadowShader)
		at := geom.V2(xf.X.X*f.Shadow.X+xf.Y.X*f.Shadow.Y, xf.X.Y*f.Shadow.X+xf.Y.Y*f.Shadow.Y).Scale(scale)
		e.SetVec2("uOffset", at)
		c, s := f.Shadow.Color, f.Shadow.Color.SRGB()
		e.SetVec4("uShadow", geom.Vec4{X: s[0] * c.A, Y: s[1] * c.A, Z: s[2] * c.A, W: c.A})
		return blurEffects(on, append(fx, e), f.Shadow.Blur/2*pixels)
	case computed.Brightness, computed.Contrast, computed.Grayscale, computed.HueRotate, computed.Invert,
		computed.OpacityFilter,
		computed.Saturate, computed.Sepia, computed.FilterURL:
	}
	m := colorMatrix(f)
	e := on.Effect(matrixShader)
	for i, name := range []string{"uR", "uG", "uB", "uA"} {
		e.SetVec4(name, geom.Vec4{X: m[i][0], Y: m[i][1], Z: m[i][2], W: m[i][3]})
	}
	e.SetVec4("uO", geom.Vec4{X: m[0][4], Y: m[1][4], Z: m[2][4], W: m[3][4]})
	return append(fx, e)
}

// blurEffects appends a Gaussian blur of deviation sigma pixels, across
// then down, to fx, in the passes blurPasses splits it into, each named
// by its way and its step; none for a blur that shows nothing.
func blurEffects(on Pictures, fx []*render.Effect, sigma float32) []*render.Effect {
	if !blurs(sigma) {
		return fx
	}
	passes := blurPasses(sigma)
	for _, way := range []struct {
		name string
		axis geom.Vec2
	}{
		{"horizontal", geom.V2(1, 0)},
		{"vertical", geom.V2(0, 1)},
	} {
		for _, p := range passes {
			e := on.Effect(blurShader)
			name := fmt.Sprintf("blur %s, step %g px", way.name, p.stride)
			e.SetName(name)
			e.SetVec2("uStep", way.axis.Scale(p.stride))
			e.SetFloat("uSigma", p.sigma/p.stride)
			fx = append(fx, e)
		}
	}
	return fx
}

// blurs reports whether a blur of deviation sigma pixels shows: one under a hundredth of a pixel does not.
func blurs(sigma float32) bool { return sigma >= 0.01 }

// widestBlur is the deviation past which a wider blur shows no other picture: it reaches several times
// across the largest surface there is.
const widestBlur = 1 << 16

// A blurPass blurs by a Gaussian of deviation sigma pixels, read every
// stride pixels.
type blurPass struct {
	stride, sigma float32
}

// blurPasses splits a Gaussian blur of deviation sigma pixels into
// passes whose deviations add up to it, as Gaussians do, each reading few
// taps: a pass reads every stride pixels, a power of four no wider than
// what the passes before it blurred, so it skips no detail left. A blur
// of up to narrowBlur pixels is one pass; above, each pass reaches
// 4 strides, the last up to narrowBlur strides. A blur of 64 pixels reads
// 75 taps a pixel each way where one pass reads 385.
func blurPasses(sigma float32) []blurPass {
	sigma = min(sigma, widestBlur)

	var passes []blurPass
	stride := float32(1)
	var blurred float32
	for {
		left := sqrt(sigma*sigma - blurred*blurred)
		if left <= narrowBlur*stride {
			return append(passes, blurPass{stride: stride, sigma: left})
		}
		pass := blurPass{stride: stride, sigma: 4 * stride}
		passes = append(passes, pass)
		blurred = sqrt(blurred*blurred + pass.sigma*pass.sigma)
		for 4*stride <= blurred {
			stride *= 4
		}
	}
}

// narrowBlur is the widest blur, in strides, one pass reads whole.
const narrowBlur = 8

func sqrt(v float32) float32 { return float32(math.Sqrt(float64(max(v, 0)))) }

// colorMatrix is the 4×5 matrix of a filter on colours, as Filter Effects
// defines it: rows of red, green, blue and alpha, the last column added.
func colorMatrix(f computed.Filter) [4][5]float32 {
	a := f.Amount
	m := [4][5]float32{{1}, {0, 1}, {0, 0, 1}, {0, 0, 0, 1}}
	switch f.Kind {
	case computed.Brightness:
		m[0][0], m[1][1], m[2][2] = a, a, a
	case computed.Contrast:
		for i := range 3 {
			m[i][i], m[i][4] = a, 0.5-0.5*a
		}
	case computed.Invert:
		for i := range 3 {
			m[i][i], m[i][4] = 1-2*a, a
		}
	case computed.OpacityFilter:
		m[3][3] = a
	case computed.Grayscale:
		k := 1 - a
		m[0] = [5]float32{0.2126 + 0.7874*k, 0.7152 - 0.7152*k, 0.0722 - 0.0722*k}
		m[1] = [5]float32{0.2126 - 0.2126*k, 0.7152 + 0.2848*k, 0.0722 - 0.0722*k}
		m[2] = [5]float32{0.2126 - 0.2126*k, 0.7152 - 0.7152*k, 0.0722 + 0.9278*k}
	case computed.Sepia:
		k := 1 - a
		m[0] = [5]float32{0.393 + 0.607*k, 0.769 - 0.769*k, 0.189 - 0.189*k}
		m[1] = [5]float32{0.349 - 0.349*k, 0.686 + 0.314*k, 0.168 - 0.168*k}
		m[2] = [5]float32{0.272 - 0.272*k, 0.534 - 0.534*k, 0.131 + 0.869*k}
	case computed.Saturate:
		m[0] = [5]float32{0.213 + 0.787*a, 0.715 - 0.715*a, 0.072 - 0.072*a}
		m[1] = [5]float32{0.213 - 0.213*a, 0.715 + 0.285*a, 0.072 - 0.072*a}
		m[2] = [5]float32{0.213 - 0.213*a, 0.715 - 0.715*a, 0.072 + 0.928*a}
	case computed.HueRotate:
		s, c := math.Sincos(float64(a) * math.Pi / 180)
		cos, sin := float32(c), float32(s)
		m[0] = [5]float32{0.213 + 0.787*cos - 0.213*sin, 0.715 - 0.715*cos - 0.715*sin, 0.072 - 0.072*cos + 0.928*sin}
		m[1] = [5]float32{0.213 - 0.213*cos + 0.143*sin, 0.715 + 0.285*cos + 0.140*sin, 0.072 - 0.072*cos - 0.283*sin}
		m[2] = [5]float32{0.213 - 0.213*cos - 0.787*sin, 0.715 - 0.715*cos + 0.715*sin, 0.072 + 0.928*cos + 0.072*sin}
	case computed.Blur, computed.DropShadow, computed.FilterURL:
	}
	return m
}

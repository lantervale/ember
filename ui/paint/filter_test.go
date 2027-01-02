package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/twod"
)

var _ Pictures = (*twod.Canvas)(nil)

// picturing is a recorder that also writes down its pictures: begin, end
// with its margin, show with its effects by shader.
type picturing struct {
	*recorder
	effects  []*render.Effect
	pictures []*twod.Picture
	// name is what the pictures begun now are named, begun the names of
	// those begun, in order, and shown what the canvas was named when a
	// picture was shown through effects.
	name  string
	begun []string
	shown []string
}

func (r *picturing) NamePictures(name string) string {
	before := r.name
	r.name = name
	return before
}

func newPicturing() *picturing { return &picturing{recorder: newRecorder()} }

func (r *picturing) BeginPicture() {
	r.begun = append(r.begun, r.name)
	r.add(op{Kind: "begin"})
}
func (r *picturing) EndPicture(margin float32) *twod.Picture {
	r.add(op{Kind: "end", Width: margin})
	pic := &twod.Picture{}
	r.pictures = append(r.pictures, pic)
	return pic
}

// number is pic's place among the pictures ended, from 1.
func (r *picturing) number(pic *twod.Picture) int { return slices.Index(r.pictures, pic) + 1 }

// CropPicture writes down the part cut, in the surface's points.
func (r *picturing) CropPicture(_ *twod.Picture, part geom.Rect) *twod.Picture {
	r.add(op{Kind: "crop", Rect: part})
	pic := &twod.Picture{}
	r.pictures = append(r.pictures, pic)
	return pic
}

func (r *picturing) SumPicture(pic *twod.Picture, _ ...*render.Effect) {
	r.add(op{Kind: "sum", Text: fmt.Sprint(r.number(pic))})
}

func (r *picturing) PushClipPicture(pic *twod.Picture, opts ...twod.MaskOption) {
	r.clips = append(r.clips, geom.Rect{X: -1e6, Y: -1e6, W: 2e6, H: 2e6})
	kind := "cut"
	if len(opts) > 0 {
		kind = "cut out"
	}
	r.add(op{Kind: "cut", Text: fmt.Sprintf("%s %d", kind, r.number(pic))})
}

func (r *picturing) DrawPicture(_ *twod.Picture, effects ...*render.Effect) {
	if len(effects) > 0 {
		r.shown = append(r.shown, r.name)
	}
	var names []string
	for _, e := range effects {
		names = append(names, shaderName(e.Shader()))
	}
	r.add(op{Kind: "show", Text: strings.Join(names, " ")})
	r.effects = append(r.effects, effects...)
}

func (r *picturing) DrawPictureOver(_, _ *twod.Picture, m twod.Mix, effects ...*render.Effect) {
	names := []string{fmt.Sprint(m)}
	for _, e := range effects {
		names = append(names, shaderName(e.Shader()))
	}
	r.add(op{Kind: "mix", Text: strings.Join(names, " ")})
	r.effects = append(r.effects, effects...)
}

func (r *picturing) Effect(shader string) *render.Effect { return render.NewEffect(shader) }

func shaderName(s string) string {
	switch s {
	case matrixShader:
		return "matrix"
	case blurShader:
		return "blur"
	case shadowShader:
		return "shadow"
	case luminanceShader:
		return "luminance"
	case mirroredBlurShader:
		return "mirrored"
	}
	return "?"
}

// steps are r's ops as words: pictures, clips and fills.
func (r *picturing) steps() string {
	var out []string
	for _, o := range r.ops {
		switch o.Kind {
		case "begin", "pop":
			out = append(out, o.Kind)
		case "end":
			out = append(out, fmt.Sprintf("end %g", o.Width))
		case "show":
			out = append(out, "show("+o.Text+")")
		case "sum":
			out = append(out, "sum "+o.Text)
		case "cut":
			out = append(out, o.Text)
		case "mix":
			out = append(out, "mix("+o.Text+")")
		case "push-round":
			out = append(out, fmt.Sprintf("round %g", o.Rect.X))
		case "push":
			out = append(out, fmt.Sprintf("push %g", o.Rect.X))
		case "push-mask":
			out = append(out, fmt.Sprintf("mask %g", o.Rect.X))
		case "rect":
			out = append(out, "rect")
		case "crop":
			out = append(out, fmt.Sprintf("crop %g %g %g %g", o.Rect.X, o.Rect.Y, o.Rect.W, o.Rect.H))
		}
	}
	return strings.Join(out, ", ")
}

func filtered(filters ...computed.Filter) func(s *computed.Computed) {
	return func(s *computed.Computed) {
		s.Background = blue
		s.Filters = filters
	}
}

func TestAFilteredElementAndItsContentAreOnePictureShownThroughItsFilters(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil,
		el(10, 10, 100, 100, filtered(computed.Filter{Kind: computed.Blur, Amount: 2},
			computed.Filter{Kind: computed.Grayscale,
				Amount: 1}), el(10, 10, 20, 20, bg(red))))), Scale(2))
	assert.Equal(t, "begin, rect, rect, end 6, show(blur blur matrix)", r.steps())
	require.Len(t, r.effects, 3)
	across, down := r.effects[0], r.effects[1]
	sigma, _ := across.Uniform("uSigma")
	assert.InDelta(t, 4, sigma, 1e-6, "two points, in pixels")
	step, _ := across.Uniform("uStep")
	assert.Equal(t, geom.V2(1, 0), step)
	step, _ = down.Uniform("uStep")
	assert.Equal(t, geom.V2(0, 1), step)
}

func TestAFilterUnderATransformBlursAsFarAsItIsScaled(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, func(s *computed.Computed) {
		filtered(computed.Filter{Kind: computed.Blur, Amount: 2})(s)
		s.Transform = []computed.TransformOp{{Kind: computed.ScaleOp, A: [6]float32{3, 3}}}
	}))))
	sigma, _ := r.effects[0].Uniform("uSigma")
	assert.InDelta(t, 6, sigma, 1e-5)
	assert.Contains(t, r.steps(), "end 18", "the margin, in the surface's points")
}

func TestADropShadowShowsThePictureTwiceAndFiltersAfterItTheTwo(t *testing.T) {
	shadow := computed.Filter{Kind: computed.DropShadow, Shadow: computed.Shadow{X: 4, Y: -2, Blur: 6, Color: red}}
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, filtered(shadow)))))
	assert.Equal(t, "begin, rect, end 13, show(shadow blur blur), show()", r.steps())
	at, _ := r.effects[0].Uniform("uOffset")
	assert.Equal(t, geom.V2(4, -2), at)
	sigma, _ := r.effects[1].Uniform("uSigma")
	assert.InDelta(t, 3, sigma, 1e-6, "a drop shadow's blur is a radius, twice the deviation")

	r = newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, filtered(
		computed.Filter{Kind: computed.Invert, Amount: 1}, shadow, computed.Filter{Kind: computed.Blur, Amount: 1})))))
	assert.Equal(t, "begin, begin, rect, end 13, show(matrix shadow blur blur), show(matrix), end 3, show(blur blur)",
		r.steps(), "what comes before the shadow under both, the blur after it over the two")
}

func TestAFilteredPictureIsDrawnWithoutTheClipsAroundItAndShownInThem(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(5, 5, 200, 200, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	}, el(10, 10, 100, 100, filtered(computed.Filter{Kind: computed.Sepia, Amount: 1}),
		el(0, 0, 300, 50, func(s *computed.Computed) {
			s.Background = red
			s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		}, el(0, 0, 400, 10, bg(green))))))))
	assert.Equal(t, "begin, rect, rect, push 15, rect, pop, end 0, push 5, show(matrix), pop", r.steps())
}

func TestAFilteredElementIsCutByItsClipPathAfterItsFilters(t *testing.T) {
	d := el(50, 50, 100, 100, func(s *computed.Computed) {
		filtered(computed.Filter{Kind: computed.Blur, Amount: 2})(s)
		s.OwnRare().ClipPath = circleOf(40)
	}, el(-20, -20, 140, 140, bg(red)))
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, d)))
	assert.Equal(t, "begin, rect, rect, end 6, mask 60, show(blur blur), pop", r.steps(),
		"drawn whole and blurred, then cut to the circle, its blur cut too")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 80, H: 80}, d.Ink, "the blur's ink cut to the circle")
}

func TestFiltersStartAStackingContext(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil,
		el(0, 0, 100, 100, filtered(computed.Filter{Kind: computed.Invert, Amount: 1}), el(0, 0, 10, 10,
			func(s *computed.Computed) {
				s.Background = red
				s.Position = computed.Relative
				s.ZIndex, s.ZAuto = -1, false
			})),
		el(0, 0, 100, 100, bg(green)))))
	assert.Equal(t, "rect, begin, rect, rect, end 0, show(matrix)", r.steps(),
		"painted over the flow, as a context, the child under z-index -1 in its picture")
	assert.Equal(t, "green blue red", r.order(map[color.Color]string{blue: "blue", red: "red", green: "green"}))
}

func TestASurfaceWithoutPicturesDrawsAFilteredElementUnfiltered(t *testing.T) {
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, filtered(computed.Filter{Kind: computed.Blur,
		Amount: 2})))))
	assert.Len(t, r.of("rect"), 1)
}

func TestFiltersGrowTheInkTheyBlurOrShadow(t *testing.T) {
	blurred := el(10, 10, 100, 50, filtered(computed.Filter{Kind: computed.Blur, Amount: 2}))
	shadowed := el(10, 100, 100, 50, filtered(computed.Filter{Kind: computed.DropShadow,
		Shadow: computed.Shadow{X: 10, Y: 20, Blur: 4, Color: red}}))
	t1 := tree(el(0, 0, 400, 300, nil, blurred, shadowed))
	inked(t1)
	assert.Equal(t, geom.Rect{X: -6, Y: -6, W: 112, H: 62}, blurred.Ink)
	assert.Equal(t, geom.Rect{X: 0, Y: 0, W: 116, H: 76}, shadowed.Ink)
}

func TestAFilterBlurringIntoViewIsPaintedThoughItsBoxIsOut(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(0, 305, 100, 100, filtered(computed.Filter{Kind: computed.Blur, Amount: 4}),
		el(0, 0, 10, 10, bg(red))))), Viewport(geom.Rect{W: 400, H: 300}))
	assert.Equal(t, "begin, rect, rect, end 12, show(blur blur)", r.steps(),
		"its blur reaches 12 points up, and its child too")
}

// apply is c through m, unpremultiplied and clamped as the shader does.
func apply(m [4][5]float32, c [4]float32) [4]float32 {
	var out [4]float32
	for i := range out {
		v := m[i][4]
		for k := range c {
			v += m[i][k] * c[k]
		}
		out[i] = float32(math.Round(float64(min(max(v, 0), 1))*1000) / 1000)
	}
	return out
}

func TestColourFiltersAreFilterEffectsMatrices(t *testing.T) {
	red := [4]float32{1, 0, 0, 1}
	for _, c := range []struct {
		f    computed.Filter
		in   [4]float32
		want [4]float32
	}{
		{computed.Filter{Kind: computed.Grayscale, Amount: 1}, red, [4]float32{0.213, 0.213, 0.213, 1}},
		{computed.Filter{Kind: computed.Grayscale}, red, red},
		{computed.Filter{Kind: computed.Sepia, Amount: 1}, red, [4]float32{0.393, 0.349, 0.272, 1}},
		{computed.Filter{Kind: computed.Saturate, Amount: 0}, red, [4]float32{0.213, 0.213, 0.213, 1}},
		{computed.Filter{Kind: computed.Saturate, Amount: 1}, red, red},
		{computed.Filter{Kind: computed.HueRotate, Amount: 0}, red, red},
		{computed.Filter{Kind: computed.HueRotate, Amount: 360}, red, red},
		{computed.Filter{Kind: computed.HueRotate, Amount: 180}, red, [4]float32{0, 0.426, 0.426, 1}},
		{computed.Filter{Kind: computed.Invert, Amount: 1}, red, [4]float32{0, 1, 1, 1}},
		{computed.Filter{Kind: computed.Invert, Amount: 0.5}, red, [4]float32{0.5, 0.5, 0.5, 1}},
		{computed.Filter{Kind: computed.OpacityFilter, Amount: 0.25}, red, [4]float32{1, 0, 0, 0.25}},
		{computed.Filter{Kind: computed.Brightness, Amount: 0.5}, red, [4]float32{0.5, 0, 0, 1}},
		{computed.Filter{Kind: computed.Contrast, Amount: 0}, red, [4]float32{0.5, 0.5, 0.5, 1}},
		{computed.Filter{Kind: computed.Contrast, Amount: 2}, [4]float32{0.6, 0.4, 0.5, 1}, [4]float32{0.7, 0.3, 0.5, 1}},
	} {
		assert.Equal(t, c.want, apply(colorMatrix(c.f), c.in), "%+v", c.f)
	}
}

func TestAWideBlurIsSpreadOverPassesOfFewTaps(t *testing.T) {
	for _, sigma := range []float32{9, 20, 64, 200, 1000} {
		passes := blurPasses(sigma)
		require.Greater(t, len(passes), 1, "σ %g", sigma)
		var variance, reached float64
		for i, p := range passes {
			taps := 2*math.Ceil(3*float64(p.sigma)/float64(p.stride)) + 1
			limit := 25.0
			if i == len(passes)-1 {
				limit = 49
			}
			assert.LessOrEqual(t, taps, limit, "σ %g, pass %d", sigma, i)
			assert.LessOrEqual(t, float64(p.stride), max(reached, 1), "σ %g, pass %d: no wider than what is blurred", sigma, i)
			variance += float64(p.sigma) * float64(p.sigma)
			reached = math.Sqrt(variance)
		}
		assert.InEpsilon(t, sigma, reached, 1e-4, "the passes blur as one of σ %g", sigma)
	}
}

func TestANarrowBlurIsOnePass(t *testing.T) {
	assert.Equal(t, []blurPass{{stride: 1, sigma: 8}}, blurPasses(8))
}

// A blur of any width is split into a handful of passes, one wider than any surface as the widest.
func TestABlurOfAnyWidthIsAHandfulOfPasses(t *testing.T) {
	widest := blurPasses(widestBlur)
	assert.LessOrEqual(t, len(widest), 20)

	for _, sigma := range []float32{2 * widestBlur, 1e18, 1e20, math.MaxFloat32, float32(math.Inf(1))} {
		assert.Equal(t, widest, blurPasses(sigma), "%v", sigma)
	}
}

// A blur whose width is no number is none, as one too narrow to show.
func TestABlurThatShowsNothingHasNoEffects(t *testing.T) {
	for _, sigma := range []float32{float32(math.NaN()), -1, 0, 0.001} {
		assert.Empty(t, blurEffects(newPicturing(), nil, sigma), "%v", sigma)
		assert.Empty(t, mirroredBlur(newPicturing(), nil, sigma, geom.Vec4{}), "%v", sigma)
	}
}

func TestAWideFilterBlurStepsFurtherEachPass(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil,
		el(10, 10, 100, 100, filtered(computed.Filter{Kind: computed.Blur, Amount: 32})))), Scale(2))
	assert.Equal(t, "begin, rect, end 96, show(blur blur blur blur blur blur)", r.steps())
	var steps []geom.Vec2
	var deviations []float32
	for _, e := range r.effects {
		step, _ := e.Uniform("uStep")
		along, ok := step.(geom.Vec2)
		require.True(t, ok)
		steps = append(steps, along)
		sigma, _ := e.Uniform("uSigma")
		deviation, ok := sigma.(float32)
		require.True(t, ok)
		deviations = append(deviations, deviation)
	}
	assert.Equal(t, []geom.Vec2{{X: 1}, {X: 4}, {X: 16}, {Y: 1}, {Y: 4}, {Y: 16}}, steps)
	var names []string
	for _, e := range r.effects {
		names = append(names, e.Name())
	}
	assert.Equal(t, []string{
		"blur horizontal, step 1 px",
		"blur horizontal, step 4 px",
		"blur horizontal, step 16 px",
		"blur vertical, step 1 px",
		"blur vertical, step 4 px",
		"blur vertical, step 16 px",
	}, names, "each pass is named by what it does")
	assert.InDelta(t, 4, deviations[0], 1e-6, "in steps of the pass")
	assert.InDelta(t, 4, deviations[1], 1e-6)
}

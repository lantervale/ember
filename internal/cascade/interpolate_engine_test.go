package cascade //nolint:testpackage // tests the unexported interpolations and the longhands' table

import (
	"math"
	"testing"
	"unique"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

func TestEveryLonghandDeclaresHowItAnimates(t *testing.T) {
	for _, name := range properties.Order {
		p, ok := engineProps[name]
		switch {
		case !ok:
			t.Errorf("%s: no prop", name)
		case p.anim.kind == undeclared:
			t.Errorf("%s: declares no animation type", name)
		case p.anim.moves() && (p.anim.lerp == nil || p.anim.equal == nil):
			t.Errorf("%s: interpolates without lerp and equal", name)
		}
	}
}

func TestATransitionOfAShorthandCoversItsLonghands(t *testing.T) {
	list := []computed.Transition{{Property: "margin", Duration: 1}, {Property: "border-color", Duration: 2}}
	if tr, ok := transitionFor(list, "margin-left", properties.Flow{}); !ok || tr.Duration != 1 {
		t.Error("margin covers margin-left")
	}
	if tr, ok := transitionFor(list, "border-top-color", properties.Flow{}); !ok || tr.Duration != 2 {
		t.Error("border-color covers border-top-color")
	}
	if _, ok := transitionFor(list, "border-top-width", properties.Flow{}); ok {
		t.Error("border-color doesn't cover border-top-width")
	}
}

func TestLengthsInterpolate(t *testing.T) {
	cases := []struct {
		name     string
		a, b     computed.Length
		t        float32
		nonNeg   bool
		want     computed.Length
		lerpable bool
	}{
		{"px", px(10), px(20), 0.25, false, px(12.5), true},
		{"px and % mix", px(100), pct(50), 0.35, false,
			computed.Length{Kind: computed.Fixed, Px: 65, Percent: 17.5, IsPercent: true}, true},
		{"negative past an end", px(0), px(10), -0.5, false, px(-5), true},
		{"clamped at zero", px(0), px(10), -0.5, true, px(0), true},
		{"fr", computed.Length{Kind: computed.Fr, Px: 1}, computed.Length{Kind: computed.Fr, Px: 3}, 0.35, true,
			computed.Length{Kind: computed.Fr, Px: 1.7}, true},
		{"auto and a length flip", computed.Length{}, px(10), 0.5, false, computed.Length{}, false},
		{"auto with auto", computed.Length{}, computed.Length{}, 0.5, false, computed.Length{}, true},
		{"none and a length flip", computed.Length{Kind: computed.None}, px(10), 0.5, false,
			computed.Length{Kind: computed.None}, false},
	}
	for _, c := range cases {
		got, ok := lerpLength(c.a, c.b, c.t, c.nonNeg)
		if ok != c.lerpable || ok && (got.Kind != c.want.Kind || !nearf(got.Px, c.want.Px) ||
			!nearf(got.Percent, c.want.Percent) || got.IsPercent != c.want.IsPercent) {
			t.Errorf("%s: got %+v %v, want %+v %v", c.name, got, ok, c.want, c.lerpable)
		}
	}
}

func TestACalcOfMinInterpolatesAsASum(t *testing.T) {
	least := computed.NewCalc([]computed.CalcStep{
		{Op: computed.CalcPush, Px: 10},
		{Op: computed.CalcPush, Percent: 10},
		{Op: computed.CalcMin, N: 2},
	})
	c := unique.Make(least)
	a := computed.Length{Kind: computed.Fixed, IsPercent: true, Calc: c, Px: 10}
	got, ok := lerpLength(a, px(100), 0.35, false)
	if !ok {
		t.Fatal("a calc() interpolates")
	}
	calc := got.Calc.Value()
	for ref, want := range map[float32]float32{50: 0.65*5 + 35, 400: 0.65*10 + 35} {
		if v := calc.At(ref); !nearf(v, want) {
			t.Errorf("against %v: %v, want %v", ref, v, want)
		}
	}
}

func TestPositionsInterpolateFromTheStartEdge(t *testing.T) {
	right := computed.BackgroundPosition{X: px(10), Y: pct(0), FromRight: true}
	got, ok := positions.lerp(right, computed.TopLeft, 0.35)
	if !ok || got.FromRight || !nearf(got.X.Percent, 65) || !nearf(got.X.Px, -6.5) || !got.X.IsPercent {
		t.Errorf("right 10px to 0: %+v", got.X)
	}
}

func TestRepeatableListsRepeatToTheirLeastCommonMultiple(t *testing.T) {
	a := []computed.BackgroundPosition{computed.TopLeft, {X: px(10), Y: px(10)}}
	b := []computed.BackgroundPosition{{X: px(100), Y: px(50)}, {X: px(20), Y: px(20)}, {X: px(30), Y: px(30)}}
	got, ok := repeatable(positions, computed.TopLeft).lerp(a, b, 0.5)
	if !ok || len(got) != 6 {
		t.Fatalf("got %d positions, %v", len(got), ok)
	}
	if !nearf(got[1].X.Px, 15) || !nearf(got[3].X.Px, 55) {
		t.Errorf("item by item: %+v %+v", got[1].X, got[3].X)
	}
	auto := computed.BackgroundSize{Width: px(10)}
	if _, lerped := repeatable(backgroundSizes, computed.BackgroundSize{}).lerp(
		[]computed.BackgroundSize{auto}, []computed.BackgroundSize{{Width: px(10), Height: px(4)}}, 0.5); lerped {
		t.Error("auto against a length flips the list")
	}
	if _, lerped := backgroundSizes.lerp(computed.BackgroundSize{Scale: computed.ScaleCover}, auto, 0.5); lerped {
		t.Error("cover flips")
	}
}

func TestNumbersAndIntegers(t *testing.T) {
	if v, _ := numbers(0, 1).lerp(0.2, 1, 1.5); v != 1 {
		t.Errorf("opacity past its end: %v", v)
	}
	for _, c := range []struct {
		a, b int
		t    float32
		want int
	}{{0, 3, 0.35, 1}, {0, 3, 0.5, 2}, {0, -3, 0.5, -1}, {0, -3, 0.501, -2}, {400, 700, 0.35, 505}} {
		if v, _ := integers(math.MinInt).lerp(c.a, c.b, c.t); v != c.want {
			t.Errorf("%d to %d at %v: %d, want %d", c.a, c.b, c.t, v, c.want)
		}
	}
	if _, ok := counts.lerp(0, 5, 0.5); ok {
		t.Error("column-count auto flips")
	}
	if v, _ := ratios.lerp(computed.Ratio{W: 1, H: 1}, computed.Ratio{W: 4, H: 1}, 0.35); !nearf(v.Value(), 1.6245) {
		t.Errorf("aspect-ratio by its logarithm: %v", v)
	}
	if v, _ := widths.lerp(10, 0, 1.5); v != 0 {
		t.Errorf("a width under none: %v", v)
	}
}

func TestBackgroundSizesAddWidthToWidthAndHeightToHeight(t *testing.T) {
	fixed := func(v float32) computed.Length { return computed.Length{Kind: computed.Fixed, Px: v} }
	size := func(w, h computed.Length) computed.BackgroundSize {
		return computed.BackgroundSize{Width: w, Height: h}
	}
	under := []computed.BackgroundSize{size(fixed(40), fixed(40))}
	added := []computed.BackgroundSize{size(fixed(60), fixed(60)), size(fixed(260), fixed(260))}
	auto := computed.Length{}

	sum, summed := repeatable(backgroundSizes, computed.BackgroundSize{}).add(added, under, false)
	autos, autosSummed := backgroundSizes.add(size(auto, fixed(10)), size(auto, fixed(20)), false)
	_, mixed := backgroundSizes.add(size(auto, fixed(10)), size(fixed(5), fixed(20)), false)
	_, contained := backgroundSizes.add(computed.BackgroundSize{Scale: computed.ScaleContain}, size(fixed(5), fixed(5)),
		false)

	assert.True(t, summed)
	assert.Equal(t, []computed.BackgroundSize{size(fixed(100), fixed(100)), size(fixed(300), fixed(300))}, sum,
		"each layer of the longer list over the underlying one repeated")
	assert.True(t, autosSummed)
	assert.Equal(t, size(auto, fixed(30)), autos, "auto with auto stays auto")
	assert.False(t, mixed, "auto does not add to a length")
	assert.False(t, contained, "contain does not add")
}

func TestWidthsSnapToDevicePixels(t *testing.T) {
	for _, c := range []struct {
		dppx, v float32
		least   bool
		want    float32
	}{
		{1, 4.7, true, 4}, {2, 4.7, true, 4.5}, {1, 0.2, true, 1}, {2, 0.2, true, 0.5}, {2, 0, true, 0},
		{1, -3.7, false, -3}, {2, -3.7, false, -3.5}, {2, 0.3, false, 0}, {3, 1, true, 1}, {0, 2.5, false, 2},
		{0.8, 2, true, 2},
	} {
		m := &measures{dppx: c.dppx}
		if got := m.snap(c.v, c.least); !nearf(got, c.want) {
			t.Errorf("%v at %v dppx: %v, want %v", c.v, c.dppx, got, c.want)
		}
	}
}

func TestSpacingsKeepLayoutUnitsOfDevicePixels(t *testing.T) {
	for _, c := range []struct {
		dppx, v, want float32
	}{
		{1, 3.7, 3.6875}, {1, 0.3, 0.296875}, {1, 3.2, 3.1875}, {1.5, 3.7, 3.6979167}, {1.5, 0.3, 0.29166666},
		{2, 3.7, 3.6953125}, {2, 6.5, 6.5}, {1.5, 1, 1}, {0, 2.5, 2.5},
	} {
		m := &measures{dppx: c.dppx}
		if got := m.layoutUnits(c.v); !nearf(got, c.want) {
			t.Errorf("%v at %v dppx: %v, want %v, as Chrome 159", c.v, c.dppx, got, c.want)
		}
	}
}

func TestKindsThatOnlyMatchTheirOwn(t *testing.T) {
	if _, ok := lineHeights.lerp(computed.LineHeight{Factor: 1}, computed.LineHeight{Px: 30}, 0.5); ok {
		t.Error("a number and a length flip")
	}
	if v, ok := lineHeights.lerp(computed.LineHeight{Factor: 1}, computed.LineHeight{Factor: 3}, 0.35); !ok ||
		!nearf(v.Factor, 1.7) {
		t.Errorf("two numbers: %+v", v)
	}
	if _, ok := lineHeights.lerp(computed.LineHeight{Normal: true}, computed.LineHeight{Factor: 3}, 0.5); ok {
		t.Error("normal flips")
	}
	number := computed.ImageWidth{Kind: computed.WidthTimes, V: 1}
	if _, ok := imageWidths.lerp(computed.All(number), computed.All(computed.ImageWidth{Kind: computed.WidthLength, V: 3}),
		0.5); ok {
		t.Error("a number and a length flip")
	}
	ten := computed.All(computed.ImageSlice{V: 10})
	thirty := computed.All(computed.ImageSlice{V: 30})
	if v, ok := imageSlices.lerp(ten, thirty, 0.35); !ok || !nearf(v.Top.V, 17) {
		t.Errorf("slices: %+v", v)
	}
	if _, ok := imageSlices.lerp(computed.WholeSlice(), thirty, 0.35); ok {
		t.Error("a percentage flips against a number")
	}
}

func TestVisibilityIsVisibleWhileEitherEndIs(t *testing.T) {
	for _, c := range []struct {
		a, b bool
		t    float32
		want bool
	}{{true, false, 0.99, true}, {false, true, 0.01, true}, {false, true, 0, false}, {true, false, 1, false}} {
		if v, _ := visibility.lerp(c.a, c.b, c.t); v != c.want {
			t.Errorf("%v to %v at %v: %v", c.a, c.b, c.t, v)
		}
	}
}

func TestShadowsPadWithTransparentOnes(t *testing.T) {
	red := color.Color{R: 1, A: 1}
	got, ok := shadows.lerp([]computed.Shadow{{X: 1, Y: 2, Blur: 3, Color: red}}, nil, 0.35)
	if !ok || len(got) != 1 || !nearf(got[0].X, 0.65) || !nearf(got[0].Color.A, 0.65) || !nearf(got[0].Color.R, 1) {
		t.Errorf("to none: %+v", got)
	}
	if _, lerped := shadows.lerp([]computed.Shadow{{Inset: true}}, []computed.Shadow{{}}, 0.5); lerped {
		t.Error("an inset and an outer shadow flip")
	}
}

func TestTrackListsOfTheSameShapeInterpolate(t *testing.T) {
	list := func(a, fr float32, name string) []computed.TrackRepeat {
		return []computed.TrackRepeat{{Count: 1, Tracks: []computed.Track{{Min: px(a), Max: px(a)}}, Before: []string{name}},
			{Count: 1, Tracks: []computed.Track{{Min: computed.Length{Kind: computed.Fr, Px: fr},
				Max: computed.Length{Kind: computed.Fr, Px: fr}}}}}
	}
	got, ok := trackLists.lerp(list(100, 1, "a"), list(200, 3, "c"), 0.35)
	if !ok || !nearf(got[0].Tracks[0].Min.Px, 135) || !nearf(got[1].Tracks[0].Max.Px, 1.7) || got[0].Before[0] != "a" {
		t.Errorf("at 0.35: %+v", got)
	}
	if got, _ = trackLists.lerp(list(100, 1, "a"), list(200, 3, "c"), 0.5); got[0].Before[0] != "c" {
		t.Error("names flip halfway")
	}
	if _, lerped := trackLists.lerp(list(100, 1, "a")[:1], list(200, 3, "c"), 0.5); lerped {
		t.Error("lists of other lengths flip")
	}
}

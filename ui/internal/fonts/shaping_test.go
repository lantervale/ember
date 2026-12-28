package fonts //nolint:testpackage // tests unexported internals

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/varfont/varfonttest"
)

func TestAVariableFaceIsShapedAtItsInstance(t *testing.T) {
	s, featuredTTF := featured(t)
	ttf := varfonttest.Build(varfonttest.Options{Source: featuredTTF})
	loaded(t, s, Descriptors{Family: "Varied", Weight: 400, WeightMax: 400, AutoWeight: true,
		Stretch: 100, StretchMax: 100, AutoStretch: true}, ttf)
	plain := computed.Font{Family: []string{"Varied"}, Size: 20, Weight: 400}
	bold := plain
	bold.Weight = 900
	unshaped := bold
	unshaped.Features = "-liga"
	// office is o, ffi, c, e shaped: four glyphs, each grown on either side.
	grown := float32(2 * varfonttest.Bolder * 20.0 / 2048)
	assert.InDelta(t, s.Advance(plain, "office")+4*grown, s.Advance(bold, "office"), 1e-3)
	assert.InDelta(t, s.Advance(unshaped, "office")-units(569+569+505-1383)-2*grown, s.Advance(bold, "office"),
		1e-3, "the ligature, at the instance")
}

func TestAVariableFacesLayoutIsItsInstances(t *testing.T) {
	s := Builtin()
	loaded(t, s, Descriptors{Family: "Varied", Weight: 400, WeightMax: 400, AutoWeight: true,
		Stretch: 100, StretchMax: 100, AutoStretch: true}, varfonttest.Build(varfonttest.Options{Layout: true}))
	at := func(weight, stretch float32) computed.Font {
		return computed.Font{Family: []string{"Varied"}, Size: 20, Weight: weight, Stretch: stretch}
	}
	// What hb-shape --font-size=2048 --variations=… prints, as widths.
	assert.InDelta(t, units(1286+1366), s.Advance(at(400, 100), "AV"), 1e-3)
	assert.InDelta(t, units(1246+1486), s.Advance(at(900, 100), "AV"), 1e-3, "GDEF's deltas")
	assert.InDelta(t, units(1512+1912), s.Advance(at(400, 150), "AV"), 1e-3, "GPOS's feature variations")
	assert.InDelta(t, units(1486), s.Advance(at(900, 100), "$"), 1e-3, "rvrn draws $ as S")
	assert.InDelta(t, units(1203), s.Advance(at(100, 100), "z"), 1e-3, "liga draws z as Z")
	assert.InDelta(t, units(1144), s.Advance(at(900, 100), "x^"), 1e-3, "^ is a mark")
}

// featured is the builtin set with Featured, Go with ligatures, small
// capitals, figures and kerning (internal/shape/testdata).
func featured(t *testing.T) (*Set, []byte) {
	t.Helper()
	ttf, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "shape", "testdata", "go-features.ttf"))
	require.NoError(t, err)
	s := Builtin()
	require.NoError(t, s.Add("Featured", 400, false, ttf))
	return s, ttf
}

// units is n units of the 2048 of Go's em at 20 points.
func units(n float32) float32 { return n * 20 / 2048 }

func TestTextIsMeasuredShaped(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	plain := f
	plain.Features = "-liga,-kern"
	// f_f_i is 1383 units where f, f and i are 569, 569 and 505.
	assert.InDelta(t, s.Advance(plain, "office")-units(569+569+505-1383), s.Advance(f, "office"), 1e-3)
	assert.InDelta(t, s.Advance(plain, "AV")-units(160), s.Advance(f, "AV"), 1e-3, "class kerning")
	tab := f
	tab.Features = "tnum"
	assert.InDelta(t, units(4*1339), s.Advance(tab, "0123"), 1e-3)
	goFont := computed.Font{Family: []string{"Go"}, Size: 20, Weight: 400}
	goPlain := goFont
	goPlain.Features = "smcp,tnum"
	assert.InDelta(t, s.Advance(goFont, "office 0123"), s.Advance(goPlain, "office 0123"), 1e-4,
		"a face without the features measures as it is")
}

func TestSmallCapitalsAreTheFacesWhenItHasThem(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400, Caps: computed.SmallCaps}
	drawn := s.Caps(f, "Small")
	assert.Equal(t, computed.NormalCaps, drawn.Caps)
	assert.Equal(t, "smcp|", drawn.Features)
	assert.Nil(t, drawn.SmallCaps("Small"), "nothing synthesised")
	all := f
	all.Caps, all.Features = computed.AllPetiteCaps, "tnum|kern=0"
	assert.Equal(t, "smcp,c2sc,tnum|kern=0", s.Caps(all, "Small").Features, "small capitals for petite ones")
	uni := f
	uni.Caps = computed.Unicase
	assert.Equal(t, computed.UnicaseFeatures, s.Caps(uni, "Uni").Caps)
	runs := s.Caps(uni, "Uni").SmallCaps("Uni")
	require.Len(t, runs, 2)
	assert.Equal(t, capsRun("U", "smcp,c2sc", 20), runs[0], "the capital drawn by the features, not made smaller")
	gof := f
	gof.Family = []string{"Go"}
	assert.Equal(t, computed.SmallCaps, s.Caps(gof, "Small").Caps, "Go has none: synthesised")
	assert.Greater(t, s.Advance(f, "small"), s.Advance(computed.Font{Family: []string{"Featured"}, Size: 20,
		Weight: 400}, "small"))
}

// capsRun is a run of text in Featured at size with features.
func capsRun(text, features string, size float32) computed.CapsRun {
	return computed.CapsRun{Text: text, Font: computed.Font{Family: []string{"Featured"}, Size: size, Weight: 400,
		Features: features}}
}

func TestASpaceTiesItsWordsWhereTheFaceKernsIt(t *testing.T) {
	s, _ := featured(t)
	assert.True(t, s.SpaceTies(computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}))
	assert.False(t, s.SpaceTies(computed.Font{Family: []string{"Go"}, Size: 20, Weight: 400}))
}

func TestTextShapedAmidItsNeighboursTakesTheGlyphsItsClustersStart(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	plain := f
	plain.Features = "-liga,-kern"
	assert.InDelta(t, s.Advance(plain, "A")-units(160), s.AdvanceAmid(f, "A", "", "V", "", ""), 1e-3,
		"the pair's kerning is its first glyph's")
	assert.InDelta(t, s.Advance(plain, "V"), s.AdvanceAmid(f, "V", "A", "", "", ""), 1e-3)
	assert.InDelta(t, units(1383), s.AdvanceAmid(f, "f", "o", "fice", "", ""), 1e-3,
		"the ligature is the part its first character is in")
	assert.InDelta(t, 0, s.AdvanceAmid(f, "fi", "of", "ce", "", ""), 1e-3)
	assert.InDelta(t, s.Advance(f, "ce"), s.AdvanceAmid(f, "ce", "offi", "", "", ""), 1e-3)
	assert.InDelta(t, s.Advance(f, "office"), s.AdvanceAmid(f, "o", "", "ffice", "", "")+
		s.AdvanceAmid(f, "ffi", "o", "ce", "", "")+s.AdvanceAmid(f, "ce", "offi", "", "", ""), 1e-3,
		"the parts add up to the whole")
	assert.InDelta(t, s.Advance(f, "To"), s.AdvanceAmid(f, "T", "", "o", "", "")+
		s.AdvanceAmid(f, "o", "T", "", "", ""), 1e-3)
}

func TestCaretsShareALigatureEvenlyAndGiveAPairsKerningToItsFirst(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	plain := f
	plain.Features = "-liga,-kern"
	carets := func(text, lead, trail string) []float32 {
		xs, _ := s.Carets(f, text, lead, trail, "", "")
		return xs
	}
	o, ffi, c := s.Advance(f, "o"), units(1383), s.Advance(f, "c")
	want := []float32{0, o, o + ffi/3, o + 2*ffi/3, o + ffi, o + ffi + c, s.Advance(f, "office")}
	assert.InDeltaSlice(t, want, carets("office", "", ""), 1e-3)
	_, starts := s.Carets(f, "office", "", "", "", "")
	assert.Equal(t, []bool{true, true, false, false, true, true, true}, starts, "no glyph starts inside the ligature")
	a := s.Advance(plain, "A") - units(160)
	assert.InDeltaSlice(t, []float32{0, a, s.Advance(f, "AV")}, carets("AV", "", ""), 1e-3)
	assert.InDeltaSlice(t, []float32{0, 0, 0}, carets("fi", "of", "ce"), 1e-3,
		"a ligature the text before starts is its")
	_, starts = s.Carets(f, "fi", "of", "ce", "", "")
	assert.Equal(t, []bool{false, false, true}, starts)
	assert.InDeltaSlice(t, []float32{0, o, o + ffi}, carets("of", "", "fice"), 1e-3,
		"one it starts is its first character's whole")
	assert.InDeltaSlice(t, []float32{0, a}, carets("A", "", "V"), 1e-3)
	accented := carets("e\u0301x", "", "")
	assert.InDeltaSlice(t, []float32{0, 0, s.Advance(f, "e\u0301"), s.Advance(f, "e\u0301x")}, accented, 1e-3,
		"a caret inside a grapheme cluster at its start")
}

func TestLayoutAndDrawingShapeAlike(t *testing.T) {
	s, ttf := featured(t)
	face, err := draw.ParseFace("Featured", ttf)
	require.NoError(t, err)
	for _, c := range []struct{ text, features string }{
		{"office AVATAR To", ""}, {"Small Caps 1/2", "smcp,c2sc,frac"}, {"0123 office", "tnum,-liga,dlig"},
		{"act", "dlig"},
	} {
		f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400, Features: c.features}
		assert.InDelta(t, s.Advance(f, c.text), draw.Style{Face: face, Size: 20, Features: c.features}.Measure(c.text).X,
			1e-3, "%q with %q", c.text, c.features)
	}
}

func TestATextMeasuredAmidItsNeighboursAgainJoinsNothing(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	first := s.AdvanceAmid(f, "ffi", "o", "ce", "", "")

	allocs := testing.AllocsPerRun(20, func() { s.AdvanceAmid(f, "ffi", "o", "ce", "", "") })

	assert.Zero(t, allocs, "the measure kept is found by its parts, the three not joined")
	assert.InDelta(t, first, s.AdvanceAmid(f, "ffi", "o", "ce", "", ""), 1e-3)
	kerned, alone := s.AdvanceAmid(f, "A", "", "V", "", ""), s.AdvanceAmid(f, "A", "", "", "", "")
	assert.Less(t, kerned, alone, "another trail is another measure: the pair's kerning is A's")
}

func TestARunShapedAgainIsReadFromItsKeptGlyphsUntouched(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	before := s.Advance(f, "office")
	s.Advance(f, "offices")

	assert.InDelta(t, before, s.Advance(f, "office"), 1e-3, "the scratch of a later shaping leaves the kept run alone")
	assert.NotEmpty(t, s.scratch, "the shaper worked on the set's own copy of the run")
}

// Signs a face lacks are all its glyph 0: a run of them was taken for one shaped before it.
func TestRunsOfMissingSignsAreToldApart(t *testing.T) {
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	const first, second = "漢字仮\u2069", "\u2069漢字仮"
	carets := func(s *Set, text string) []float32 {
		xs, _ := s.Carets(f, text, "", "", "", "")

		return xs
	}

	for _, text := range []string{second, "漢字仮名"} {
		fresh, _ := featured(t)
		used, _ := featured(t)
		carets(used, first)

		assert.Equal(t, carets(fresh, text), carets(used, text), "the places in %q", text)
		assert.InDelta(t, fresh.Advance(f, text), used.Advance(f, text), 0, "the width of %q", text)
	}
}

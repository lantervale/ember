package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/color"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ctl is an element box for a node of tag with attrs (name, value pairs),
// its text and marks in black.
func ctl(tag dom.Tag, w, h float32, attrs ...string) *box.Box {
	n := dom.NewElement(tag)
	for i := 0; i+1 < len(attrs); i += 2 {
		n.SetAttr(attrs[i], attrs[i+1])
	}
	b := el(10, 10, w, h, func(s *computed.Computed) {
		s.Color, s.AccentAuto, s.CaretAuto, s.Appearance = black, true, true, computed.AppearanceAuto
	})
	b.Node = n
	return b
}

func paintOne(b *box.Box, opts ...Option) *recorder {
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b)), opts...)
	return r
}

func TestACheckedCheckboxDrawsItsMarkInItsColour(t *testing.T) {
	b := ctl(dom.Input, 16, 16, "type", "checkbox")
	assert.Empty(t, paintOne(b).of("line"), "unchecked: no mark")

	dom.SetState(b.Node, dom.Checked, true)
	lines := paintOne(b).of("line")
	require.Len(t, lines, 2, "a tick is two strokes")
	for _, l := range lines {
		assert.Equal(t, black, l.Color)
		assert.True(t, geom.Rect{X: 10, Y: 10, W: 16, H: 16}.Contains(l.At), "inside the box")
	}
}

func TestAnIndeterminateCheckboxDrawsADashFromItsMachine(t *testing.T) {
	b := ctl(dom.Input, 11, 11, "type", "checkbox")
	m := &control.Checkbox{Indeterminate: true}
	r := paintOne(b, Controls(func(*dom.Node) any { return m }))
	assert.Empty(t, r.of("line"))
	dash := r.of("round")
	require.Len(t, dash, 1)
	assert.InDelta(t, 8, dash[0].Rect.W, 1e-4, "8 across, as Chrome's in its box of 13")
	assert.InDelta(t, 2, dash[0].Rect.H, 1e-4)

	m.Indeterminate, m.Checked = false, true
	assert.Len(t, paintOne(b, Controls(func(*dom.Node) any { return m })).of("line"), 2,
		"the machine, not the node, says checked")
}

func TestARangeDrawsItsTrackFillAndThumbAtItsValue(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "range", "min", "0", "max", "10", "value", "5")
	r := paintOne(b)
	rounds := r.of("round")
	require.Len(t, rounds, 2, "the track, then its filled part")
	track, fill := rounds[0], rounds[1]
	assert.Equal(t, geom.Rect{X: 10, Y: 17, W: 100, H: 6}, track.Rect, "6 high along the middle")
	assert.Less(t, track.Color.A, float32(1), "without a background-color, the track is the ink, fainter")
	assert.InDelta(t, 50, fill.Rect.W, 1e-4)
	thumb := r.of("circle")
	require.Len(t, thumb, 1)
	assert.Equal(t, geom.V2(60, 20), thumb[0].At, "centred on the value")
	assert.Equal(t, float32(7), thumb[0].Radius, "14 across")

	m := &control.Range{Min: 0, Max: 10, Value: 10}
	thumb = paintOne(b, Controls(func(*dom.Node) any { return m })).of("circle")
	assert.InDelta(t, 110, thumb[0].At.X, 1e-4, "at the end, overhanging as Chrome's")
}

func TestARangesColoursFollowTheConvention(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "range", "value", "50")
	b.Style.Background, b.Style.Color = blue, white
	b.Style.AccentColor, b.Style.AccentAuto = red, false
	r := paintOne(b)
	assert.Empty(t, r.of("rect"), "no box behind it: its background-color is the track")
	rounds := r.of("round")
	require.Len(t, rounds, 2)
	assert.Equal(t, blue, rounds[0].Color, "background-color: the track")
	assert.Equal(t, red, rounds[1].Color, "accent-color: the fill")
	assert.Equal(t, red, r.of("circle")[0].Color, "accent-color: the thumb")

	b.Style.AccentAuto = true
	assert.Equal(t, white, paintOne(b).of("circle")[0].Color, "color: the thumb without an accent")
}

// A hovered range darkens its fill, and its thumb while the pointer is on
// it, as Chrome shades its accent; a press lightens them, the thumb only
// where the press began on it.
func TestARangesAccentIsShadedAsChromes(t *testing.T) {
	accent := color.Hex("#ee0044")
	hovered := computed.AccentShade(accent, computed.ShadeHovered, false)
	pressed := computed.AccentShade(accent, computed.ShadePressed, false)
	b := ctl(dom.Input, 100, 20, "type", "range", "value", "50")
	b.Style.AccentColor, b.Style.AccentAuto = accent, false
	for _, c := range []struct {
		name        string
		state       dom.State
		fill, thumb color.Color
	}{
		{"at rest", 0, accent, accent},
		{"over the track", dom.Hover | dom.ContainerHover | dom.TrackHover, hovered, accent},
		{"over the thumb", dom.Hover | dom.PartHover, hovered, hovered},
		{"a press on the track", dom.Hover | dom.Active | dom.PartHover | dom.ContainerActive | dom.TrackActive,
			pressed, hovered},
		{"a press on the thumb", dom.Hover | dom.Active | dom.PartHover | dom.PartActive, pressed, pressed},
	} {
		dom.SetState(b.Node, ^dom.State(0), false)
		dom.SetState(b.Node, c.state, true)
		r := paintOne(b)
		assert.Equal(t, c.fill, r.of("round")[1].Color, "%s: the fill", c.name)
		assert.Equal(t, c.thumb, r.of("circle")[0].Color, "%s: the thumb", c.name)
	}
}

// A vertical range runs down its box, up it in rtl, and a range of
// appearance slider-vertical up it.
func TestAVerticalRangeRunsDownItsBox(t *testing.T) {
	b := ctl(dom.Input, 20, 100, "type", "range", "value", "25")
	b.Style.Mode = computed.VerticalLR
	r := paintOne(b)
	rounds := r.of("round")
	require.Len(t, rounds, 2)
	assert.Equal(t, geom.Rect{X: 17, Y: 10, W: 6, H: 100}, rounds[0].Rect, "the track down the middle")
	assert.Equal(t, geom.Rect{X: 17, Y: 10, W: 6, H: 25}, rounds[1].Rect, "filled from the top")
	assert.Equal(t, geom.V2(20, 35), r.of("circle")[0].At)

	b.Style.Dir = computed.RTL
	r = paintOne(b)
	assert.Equal(t, geom.Rect{X: 17, Y: 85, W: 6, H: 25}, r.of("round")[1].Rect, "rtl: filled from the bottom")
	assert.Equal(t, geom.V2(20, 85), r.of("circle")[0].At)

	b.Style.Dir, b.Style.Mode, b.Style.Appearance = computed.LTR, computed.HorizontalTB, computed.AppearanceSliderVertical
	assert.Equal(t, geom.V2(20, 85), paintOne(b).of("circle")[0].At, "slider-vertical: from the bottom")
}

func TestAProgressBarsTrackIsItsBackgroundAndItsFillTheAccent(t *testing.T) {
	b := ctl(dom.Progress, 200, 10, "value", "1", "max", "2")
	b.Style.Background = blue
	b.Style.AccentColor, b.Style.AccentAuto = red, false
	fills := paintOne(b).of("rect")
	require.Len(t, fills, 2, "the track once, then the fill")
	assert.Equal(t, blue, fills[0].Color)
	assert.Equal(t, red, fills[1].Color)
}

func TestProgressFillsItsShareOfTheContentBox(t *testing.T) {
	b := ctl(dom.Progress, 200, 10, "value", "30", "max", "120")
	fills := paintOne(b).of("rect")
	require.Len(t, fills, 2, "the empty bar, then its value")
	assert.Equal(t, float32(200), fills[0].Rect.W)
	assert.InDelta(t, 50, fills[1].Rect.W, 1e-4)
	assert.Equal(t, black, fills[1].Color)

	none := paintOne(ctl(dom.Progress, 200, 10)).of("rect")
	assert.Len(t, none, 1, "indeterminate: only the bar")
}

func TestAMeterIsColouredByItsRegion(t *testing.T) {
	good := ctl(dom.Meter, 100, 10, "value", "0.9", "low", "0.25", "high", "0.75", "optimum", "1")
	bad := ctl(dom.Meter, 100, 10, "value", "0.1", "low", "0.25", "high", "0.75", "optimum", "1")
	g, b := paintOne(good).of("rect"), paintOne(bad).of("rect")
	require.Len(t, g, 2)
	require.Len(t, b, 2)
	assert.Equal(t, meterColors[control.Optimum], g[1].Color)
	assert.Equal(t, meterColors[control.EvenLessGood], b[1].Color)
	assert.InDelta(t, 90, g[1].Rect.W, 1e-4)
}

func summary(ls computed.ListStyle) *box.Box {
	sum := dom.NewElement(dom.Summary)
	b := el(10, 10, 200, 20, func(s *computed.Computed) { s.Color, s.ListStyle = black, ls })
	b.Node = sum
	m := &box.Box{Kind: box.Marker, Node: sum, Style: b.Style, Size: geom.V2(20, 20),
		Lines: []box.Fragment{{Text: "▸", Rect: geom.Rect{H: 20}, Baseline: 15}}}
	b.Append(m, text(20, 0, "tile 0", b.Style))
	return b
}

func TestASummarysTriangleIsDrawnInItsMarkerBox(t *testing.T) {
	b := summary(computed.ListDisclosureClosed)
	b.Style.Font.Size = 16
	r := paintOne(b)
	tri := r.of("triangles")
	require.Len(t, tri, 1)
	assert.Equal(t, black, tri[0].Color)
	assert.InDelta(t, 10, tri[0].Rect.X, 1e-4, "from the marker's start")
	assert.InDelta(t, 0.86*0.657*16, tri[0].Rect.W, 1e-3)
	assert.InDelta(t, 0.657*16, tri[0].Rect.H, 1e-3, "closed: points right")
	assert.InDelta(t, 10+15-0.670*16, tri[0].Rect.Y, 1e-3, "its top 0.670em above the baseline")
}

func TestAnOpenSummarysTrianglePointsDown(t *testing.T) {
	b := summary(computed.ListDisclosureOpen)
	tri := paintOne(b).of("triangles")
	require.Len(t, tri, 1)
	assert.Greater(t, tri[0].Rect.W, tri[0].Rect.H)
}

func TestASummaryWithoutAMarkerDrawsNoTriangle(t *testing.T) {
	b := summary(computed.ListNone)
	b.Children = b.Children[1:]
	assert.Empty(t, paintOne(b).of("triangles"), "list-style: none lays out no marker")
}

func TestTheTriangleScalesWithTheFont(t *testing.T) {
	small := summary(computed.ListDisclosureClosed)
	big := summary(computed.ListDisclosureClosed)
	big.Style.Font.Size = 32
	assert.Greater(t, paintOne(big).of("triangles")[0].Rect.H, paintOne(small).of("triangles")[0].Rect.H)
}

// line is a one-line text layout where each rune is 8 points wide.
type line struct{ n int }

func (l line) Lines() int              { return 1 }
func (l line) Line(int) int            { return 0 }
func (l line) Span(int) (int, int)     { return 0, l.n }
func (l line) X(i int) float32         { return float32(i) * 8 }
func (l line) At(_ int, x float32) int { return int(x / 8) }
func (l line) Page() int               { return 1 }

func TestAFocusedTextInputDrawsItsSelectionUnderTheTextWithoutItsCaret(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "text")
	b.Padding = box.Edges{Left: 4}
	b.Append(text(4, 0, "hello", b.Style))
	m := control.NewText("hello")
	m.Layout = line{5}
	m.Editor.Select(1, 3)
	opts := Controls(func(*dom.Node) any { return m })

	assert.Empty(t, paintOne(b, opts).of("rect"), "unfocused: neither")
	dom.SetState(b.Node, dom.Focus, true)
	r := paintOne(b, opts)
	rects := r.of("rect")
	require.Len(t, rects, 1, "the selection, and no caret beside it, as Chrome")
	sel := rects[0]
	assert.Equal(t, geom.Rect{X: 10 + 4 + 8, Y: 10, W: 16, H: 20}, sel.Rect)
	var selAt, textAt int
	for i, o := range r.ops {
		switch {
		case o.Kind == "rect" && o.Rect == sel.Rect:
			selAt = i
		case o.Kind == "text":
			textAt = i
		}
	}
	assert.Less(t, selAt, textAt, "the selection is behind the text")

	m.Editor.Place(3, false)
	rects = paintOne(b, opts).of("rect")
	require.Len(t, rects, 1, "nothing selected: the caret alone")
	assert.Equal(t, float32(10+4+24), rects[0].Rect.X, "the caret where the selection ended")
	assert.Equal(t, float32(1), rects[0].Rect.W)
}

// bidiLine is a line of ten-point characters whose middle ones, 2 to 5,
// show right to left: selecting 1 to 4 takes b on the left and the first
// two of them at their run's right end.
type bidiLine struct{ line }

func (bidiLine) Ranges(int, int, int) [][2]float32 { return [][2]float32{{10, 20}, {40, 60}} }

func TestAFieldsSelectionIsDrawnInEachStretchItShowsIn(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "text")
	b.Append(text(0, 0, "abאבגדc", b.Style))
	dom.SetState(b.Node, dom.Focus, true)
	m := control.NewText("abאבגדc")
	m.Layout = bidiLine{line{7}}
	m.Editor.Select(1, 4)
	rects := paintOne(b, Controls(func(*dom.Node) any { return m })).of("rect")
	require.Len(t, rects, 2, "the latin b, and the first two hebrew letters at the run's other end")
	assert.Equal(t, geom.Rect{X: 10 + 10, Y: 10, W: 10, H: 20}, rects[0].Rect)
	assert.Equal(t, geom.Rect{X: 10 + 40, Y: 10, W: 20, H: 20}, rects[1].Rect)
}

func TestCaretColorAndSelectionColorPaintTheField(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "text")
	b.Style.Color, b.Style.CaretColor, b.Style.CaretAuto = black, red, false
	b.Style.SelectionColor, b.Style.HasSelection = blue, true
	b.Append(text(0, 0, "hello", b.Style))
	dom.SetState(b.Node, dom.Focus, true)
	m := control.NewText("hello")
	m.Layout = line{5}
	m.Editor.Select(1, 3)
	opts := Controls(func(*dom.Node) any { return m })
	rects := paintOne(b, opts).of("rect")
	require.Len(t, rects, 1)
	assert.Equal(t, blue, rects[0].Color, "::selection's background-color")
	m.Editor.Place(3, false)
	rects = paintOne(b, opts).of("rect")
	require.Len(t, rects, 1)
	assert.Equal(t, red, rects[0].Color, "caret-color")

	b.Style.CaretAuto, b.Style.HasSelection = true, false
	assert.Equal(t, black, paintOne(b, opts).of("rect")[0].Color, "auto: the text's colour")
	m.Editor.Select(1, 3)
	assert.Equal(t, selectionColor, paintOne(b, opts).of("rect")[0].Color,
		"the default selection without a ::selection rule")
}

func TestANeutralLinesCaretIsDrawn(t *testing.T) {
	b := ctl(dom.Unknown, 100, 20)
	b.Append(text(0, 0, "hello", b.Style))
	dom.SetState(b.Node, dom.Focus, true)
	m := control.NewText("hello")
	m.Layout = line{5}
	m.Editor.Place(3, false)
	opts := Controls(func(*dom.Node) any { return m })
	assert.Empty(t, paintOne(b, opts).of("rect"), "an element that edits nothing")

	dom.SetBehaviour(b.Node, dom.EditLine)

	rects := paintOne(b, opts).of("rect")
	require.Len(t, rects, 1)
	assert.Equal(t, geom.Rect{X: 10 + 24, Y: 10, W: 1, H: 20}, rects[0].Rect)
}

func TestAReadOnlyInputDrawsNoCaret(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "text")
	dom.SetState(b.Node, dom.Focus, true)
	m := control.NewText("x")
	m.Layout = line{1}
	m.SetReadOnly(true)
	assert.Empty(t, paintOne(b, Controls(func(*dom.Node) any { return m })).of("rect"))
}

func TestAModalDialogDimsTheWholeViewportBehindIt(t *testing.T) {
	neutral := ctl(dom.Unknown, 100, 60)
	dom.SetBehaviour(neutral.Node, dom.OpensModal)

	t.Run("dialog", func(t *testing.T) { dimsBehind(t, ctl(dom.Dialog, 100, 60)) })
	t.Run("neutral", func(t *testing.T) { dimsBehind(t, neutral) })
}

func dimsBehind(t *testing.T, b *box.Box) {
	t.Helper()
	b.Style.Background, b.Style.Position, b.Style.ZAuto = white, computed.FixedPosition, true
	withBackdrop(b)
	m := &control.Dialog{}
	m.ShowModal()
	r := paintOne(b, Controls(func(*dom.Node) any { return m }))
	fills := r.of("rect")
	require.Len(t, fills, 2)
	assert.Equal(t, geom.Rect{W: 400, H: 300}, fills[0].Rect, "the backdrop over the root")
	assert.Equal(t, backdrop, fills[0].Color, "in its ::backdrop colour")
	assert.Equal(t, white, fills[1].Color, "then the dialog")

	m.Show()
	assert.Len(t, paintOne(b, Controls(func(*dom.Node) any { return m })).of("rect"), 1, "a plain dialog: no backdrop")
}

var _ textedit.Layout = line{}

func TestAModalDialogsBackdropTakesThePagesClicks(t *testing.T) {
	button := el(0, 0, 50, 20, nil)
	dlg := ctl(dom.Dialog, 100, 60)
	dlg.Style.Position, dlg.Style.ZAuto = computed.FixedPosition, true
	dlg.Pos = geom.V2(150, 100)
	m := &control.Dialog{}
	find := Controls(func(n *dom.Node) any {
		if n == dlg.Node {
			return m
		}
		return nil
	})
	tr := tree(el(0, 0, 400, 300, nil, button, dlg))
	assert.Same(t, button, HitTest(tr, geom.V2(5, 5), find), "closed, the page takes it")
	m.ShowModal()
	assert.Same(t, dlg, HitTest(tr, geom.V2(5, 5), find), "modal, the backdrop is the dialog's")
}

func TestTheCaretBlinksOnHalfSecondsLikeUIs(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "text")
	dom.SetState(b.Node, dom.Focus, true)
	m := control.NewText("x")
	m.Layout = line{1}
	find := Controls(func(*dom.Node) any { return m })
	assert.Len(t, paintOne(b, find).of("rect"), 1, "without a time, always lit")
	assert.Len(t, paintOne(b, find, Time(0.2)).of("rect"), 1)
	assert.Empty(t, paintOne(b, find, Time(0.7)).of("rect"))
	assert.Len(t, paintOne(b, find, Time(1.1)).of("rect"), 1)
}

func TestAnIndeterminateProgressSlidesASegmentAcrossItsBar(t *testing.T) {
	b := ctl(dom.Progress, 300, 10)
	at := func(s float32) op {
		r := paintOne(b, Time(s))
		fills := r.of("rect")
		require.Len(t, fills, 2, "the bar, then the segment")
		return fills[1]
	}
	a, z := at(0.3), at(0.9)
	assert.Equal(t, float32(100), a.Rect.W, "a third of the bar")
	assert.Greater(t, z.Rect.X, a.Rect.X, "it moves right")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 300, H: 10}, a.Clip, "clipped to the bar")
	assert.InDelta(t, at(0.3).Rect.X, at(0.3+progressPeriod).Rect.X, 1e-3, "and comes round again")
}

func TestAPlaceholderDrawsInItsColourAt54Percent(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "text", "placeholder", "Name")
	shadow := dom.NewText("Name")
	run := text(2, 0, "Name", b.Style)
	run.Node = shadow
	b.Append(run)
	dom.Data(b.Node).SetShadow(shadow)

	assert.Equal(t, black, paintOne(b).of("text")[0].Color, "a value draws in the colour")
	dom.Data(b.Node).SetPlaceholder(true)
	c := paintOne(b).of("text")[0].Color
	assert.Equal(t, float32(0), c.R)
	assert.InDelta(t, 0.54, c.A, 1e-6, "Chrome's ::placeholder")

	other := dom.NewText("x")
	run.Node = other
	assert.Equal(t, black, paintOne(b).of("text")[0].Color, "only the shadow run is the placeholder")
}

func TestASwitchDrawsItsThumbAtTheEndItIsSetTo(t *testing.T) {
	b := ctl(dom.Input, 32, 18, "type", "checkbox", "switch", "")
	off := paintOne(b)
	assert.Empty(t, off.of("line"), "no tick on a switch")
	thumb := off.of("circle")
	require.Len(t, thumb, 1)
	assert.Equal(t, geom.V2(10+9, 10+9), thumb[0].At, "off: at the start")
	assert.Equal(t, float32(7), thumb[0].Radius, "inset 2 from the track")
	assert.Equal(t, black, thumb[0].Color, "in the element's colour")

	dom.SetState(b.Node, dom.Checked, true)
	on := paintOne(b).of("circle")
	assert.Equal(t, geom.V2(10+32-9, 10+9), on[0].At, "on: at the end")
	assert.Empty(t, paintOne(b).of("line"))

	m := &control.Checkbox{}
	assert.Equal(t, float32(19), paintOne(b, Controls(func(*dom.Node) any { return m })).of("circle")[0].At.X,
		"the machine says off")
}

func TestALiveSetKeepsWhatTimeMoves(t *testing.T) {
	quiet := ctl(dom.Input, 100, 20, "type", "text")
	m := control.NewText("x")
	m.Layout = line{1}
	find := Controls(func(*dom.Node) any { return m })
	var live LiveSet
	paintOne(quiet, find, Live(&live))
	assert.False(t, live.Any(), "an unfocused field")
	dom.SetState(quiet.Node, dom.Focus, true)
	paintOne(quiet, find, Time(0.7), Live(&live))
	assert.True(t, live.Any(), "a focused field's caret blinks, even while it is off")

	paintOne(ctl(dom.Progress, 200, 10), Time(0.3), Live(&live))
	assert.True(t, live.Any(), "an indeterminate progress slides")
	paintOne(ctl(dom.Progress, 200, 10, "value", "1"), Time(0.3), Live(&live))
	assert.False(t, live.Any(), "a known one doesn't")
}

// focusedField is a focused text input with its machine, at (10, 10).
func focusedField() (*box.Box, Option) {
	b := ctl(dom.Input, 100, 20, "type", "text")
	b.Append(text(0, 0, "hello", b.Style))
	m := control.NewText("hello")
	m.Layout = line{5}
	dom.SetState(b.Node, dom.Focus, true)
	return b, Controls(func(n *dom.Node) any {
		if n == b.Node {
			return m
		}
		return nil
	})
}

func TestACaretIsAChunkOfTheFrameDrawnAgainInItsGap(t *testing.T) {
	field, find := focusedField()
	c, list := onCanvas(t)
	from := c.Mark()
	Paint(c, tree(el(0, 0, 400, 300, nil, field)), find, Time(0))
	whole := slices.Clone(list().Unindexed())

	c.Truncate(from)
	var live LiveSet
	Paint(c, tree(el(0, 0, 400, 300, nil, field)), find, Time(0), Live(&live))
	require.True(t, live.Any())
	require.True(t, live.Kept())
	require.Len(t, live.Gaps(), 1, "the caret")
	var r twod.Recording
	require.True(t, c.KeepAround(from, live.Gaps(), &r))

	c.Truncate(from)
	require.True(t, c.ReplayAround(&r, func(i int) { FillGap(c, &live, i, 0, find) }))
	assert.Equal(t, whole, list().Flat().Unindexed(), "the frame round it by reference, the caret again: a whole paint")
}

func TestAPartInAPictureMakesTheContextHoldingItAChunk(t *testing.T) {
	field, find := focusedField()
	faded := el(0, 0, 200, 100, func(s *computed.Computed) {
		s.Filters = []computed.Filter{{Kind: computed.Grayscale, Amount: 1}}
		s.Position, s.ZAuto, s.ZIndex = computed.Relative, false, 1
	}, field)
	faded.Node = dom.NewElement(dom.Div)
	beside := el(0, 150, 200, 100, func(s *computed.Computed) {
		s.Position, s.ZAuto, s.ZIndex = computed.Relative, false, 2
	}, ctl(dom.Progress, 200, 10))
	beside.Node = dom.NewElement(dom.Div)
	c, _ := onCanvas(t)
	var live LiveSet
	Paint(c, tree(el(0, 0, 400, 300, nil, faded, beside)), find, Time(0.3), Live(&live))

	require.Len(t, live.Gaps(), 2, "the faded context whole, then the slide")
	assert.True(t, live.Apart(faded.Node), "the context holding the caret in its picture")
	assert.False(t, live.Apart(beside.Node), "not the one round the slide, a chunk of its own")
}

func TestAChunkInAMovingContextIsDrawnAgainWithIt(t *testing.T) {
	field, find := focusedField()
	moving := el(0, 0, 200, 100, func(s *computed.Computed) {
		s.Position, s.ZAuto, s.ZIndex = computed.Relative, false, 1
	}, field)
	moving.Node = dom.NewElement(dom.Div)
	c, list := onCanvas(t)
	var live LiveSet
	frame := Frame{Live: &live, Moving: func(n *dom.Node) bool { return n == moving.Node }}
	Paint(c, tree(el(0, 0, 400, 300, nil, moving)), find, Each(&frame))

	require.Len(t, live.Gaps(), 1, "the moving context, the caret's chunk inside it")
	assert.True(t, live.Apart(moving.Node))
	assert.True(t, live.Timed())
	before := len(list().Vertices)
	FillGap(c, &live, 0, 0, find)
	assert.Greater(t, len(list().Vertices), before, "drawn again whole, the caret with it")
}

func TestASurfaceThatMarksNoDrawingKeepsNoChunk(t *testing.T) {
	field, find := focusedField()
	var live LiveSet
	Paint(newRecorder(), tree(el(0, 0, 400, 300, nil, field)), find, Time(0), Live(&live))
	assert.False(t, live.Kept())
	assert.Nil(t, live.Gaps())
}

func TestALivePartKeepsItsClipsThroughOtherPaints(t *testing.T) {
	field, find := focusedField()
	scroller := func() *box.Box {
		return el(0, 0, 300, 200, func(s *computed.Computed) {
			s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		}, field)
	}
	var live LiveSet
	Paint(newRecorder(), tree(el(0, 0, 400, 300, nil, scroller())), find, Time(0), Live(&live))
	require.True(t, live.Any())
	clipped := func(children ...*box.Box) *box.Box {
		return el(1, 1, 30, 20, func(s *computed.Computed) {
			s.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		}, children...)
	}
	other := clipped(clipped(clipped(clipped(el(0, 0, 10, 10, bg(red))))))
	for range 4 {
		Paint(newRecorder(), tree(el(0, 0, 400, 300, nil, other)))
	}
	on := newRecorder()
	FillGap(on, &live, 0, 0, find)
	var pushed []geom.Rect
	for _, o := range on.of("push") {
		pushed = append(pushed, o.Rect)
	}
	assert.Contains(t, pushed, geom.Rect{W: 300, H: 200},
		"the caret clipped by its own scroller, not by what was painted since")
}

func TestEachTakesTheFrameAsItStandsAtEachPaint(t *testing.T) {
	field, find := focusedField()
	page := tree(el(0, 0, 400, 300, nil, field))
	whole := len(paintOne(field, find, Time(0)).of("rect"))
	var live LiveSet
	f := Frame{}
	each := Each(&f)
	r := newRecorder()
	Paint(r, page, find, each)
	assert.Len(t, r.of("rect"), whole)
	assert.False(t, live.Any(), "no set took the caret")
	f.Live = &live
	r = newRecorder()
	Paint(r, page, find, each)
	assert.Len(t, r.of("rect"), whole, "in place, by the same option")
	assert.True(t, live.Any(), "and taken")
}

func TestAModalDialogWithoutABackdropColourDimsNothingButTakesThePointer(t *testing.T) {
	b := ctl(dom.Dialog, 100, 60)
	b.Style.Background, b.Style.Position, b.Style.ZAuto = white, computed.FixedPosition, true
	m := &control.Dialog{}
	m.ShowModal()
	find := Controls(func(*dom.Node) any { return m })
	assert.Len(t, paintOne(b, find).of("rect"), 1, "the dialog alone")
	assert.Same(t, b, HitTest(tree(el(0, 0, 400, 300, nil, b)), geom.V2(300, 250), find),
		"its backdrop still the dialog's")
}

// backdrop is a ::backdrop colour for the tests' dialogs.
//
//nolint:gochecknoglobals // the tests' fixed values; Go has no constant colours or pictures
var backdrop = color.RGBA(0, 0, 0, 0.4)

func TestACheckedRadioDrawsItsDotInItsColour(t *testing.T) {
	b := ctl(dom.Input, 16, 16, "type", "radio")
	assert.Empty(t, paintOne(b).of("circle"), "unchecked: no dot")

	dom.SetState(b.Node, dom.Checked, true)
	dots := paintOne(b).of("circle")
	require.Len(t, dots, 1)
	assert.Equal(t, black, dots[0].Color)
	assert.Equal(t, geom.V2(18, 18), dots[0].At, "at the content box's centre")
	assert.InDelta(t, 6.5, dots[0].Radius, 1e-6, "Chrome's gap of 1.5 inside the ring")

	m := &control.Radio{}
	assert.Empty(t, paintOne(b, Controls(func(*dom.Node) any { return m })).of("circle"),
		"its machine unchecked wins over a stale state")
}

func TestAChunkTreeSaysWhatFramesItNeeds(t *testing.T) {
	field, find := focusedField()
	var live LiveSet
	paintOne(field, find, Time(0), Live(&live))
	blink, move := live.NeedsFrames()
	assert.True(t, blink, "a caret blinks")
	assert.False(t, move)

	paintOne(ctl(dom.Progress, 200, 10), Time(0.3), Live(&live))
	blink, move = live.NeedsFrames()
	assert.False(t, blink)
	assert.True(t, move, "a slide moves each frame")

	var still LiveSet
	frame := Frame{Ahead: geom.V2(0, 300), Live: &still}
	Paint(newRecorder(), rowedPage(), Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	blink, move = still.NeedsFrames()
	assert.False(t, blink || move, "the bars of a paint ahead move only with a scroll")
}

// drawnOps is everything a surface was asked to draw, in order.
func drawnOps(b *box.Box) []op {
	return paintOne(b).ops
}

// like is b's twin on an element of no HTML tag that does what does says.
func like(b *box.Box, does dom.Behaviour) *box.Box {
	twin := *b
	twin.Node = dom.NewNamedElement("x-gauge")
	dom.SetBehaviour(twin.Node, does)

	for _, name := range []string{"min", "max", "value", "switch"} {
		if v, given := b.Node.Attr(name); given {
			twin.Node.SetAttr(name, v)
		}
	}

	return &twin
}

func TestAnElementGivenARangeIsDrawnAsARangeInputWhereItsAppearanceIsAuto(t *testing.T) {
	bounds := []string{"min", "2", "max", "8", "value", "5"}
	input := ctl(dom.Input, 100, 20, append(bounds, "type", "range")...)
	input.Style.Background = blue
	input.Style.AccentColor, input.Style.AccentAuto = red, false

	assert.NotEmpty(t, drawnOps(input))
	assert.Equal(t, drawnOps(input), drawnOps(like(input, dom.Range)))

	input.Style.Appearance = computed.AppearanceSliderVertical
	assert.Equal(t, drawnOps(input), drawnOps(like(input, dom.Range)), "running upwards")
}

func TestAnElementGivenACheckIsDrawnAsACheckboxWhereItsAppearanceIsAuto(t *testing.T) {
	for name, attrs := range map[string][]string{
		"a checkbox": {"type", "checkbox"},
		"a switch":   {"type", "checkbox", "switch", ""},
	} {
		t.Run(name, func(t *testing.T) {
			input := ctl(dom.Input, 20, 20, attrs...)
			dom.SetState(input.Node, dom.Checked, true)
			twin := like(input, dom.Check)
			dom.SetState(twin.Node, dom.Checked, true)

			assert.NotEmpty(t, drawnOps(input))
			assert.Equal(t, drawnOps(input), drawnOps(twin))

			twin.Style.Appearance = computed.AppearanceNone
			assert.Empty(t, drawnOps(twin), "its rules draw it")
		})
	}
}

func TestAnElementGivenAProgressIsDrawnAsAProgressWhereItsAppearanceIsAuto(t *testing.T) {
	progress := ctl(dom.Progress, 100, 20, "max", "120", "value", "30")
	progress.Style.Background = blue
	progress.Style.AccentColor, progress.Style.AccentAuto = red, false

	assert.NotEmpty(t, drawnOps(progress))
	assert.Equal(t, drawnOps(progress), drawnOps(like(progress, dom.ShowsProgress)))
}

func TestAnElementThatOnlyHoldsAValueIsLeftToItsRules(t *testing.T) {
	for _, does := range []dom.Behaviour{dom.Range, dom.ShowsProgress} {
		t.Run(does.String(), func(t *testing.T) {
			b := like(ctl(dom.Input, 100, 20, "value", "50"), does)
			b.Style.Background = blue
			b.Style.Appearance = computed.AppearanceNone

			drawn := paintOne(b)

			assert.Len(t, drawn.of("rect"), 1, "its background, behind its box")
			assert.Empty(t, drawn.of("round"))
			assert.Empty(t, drawn.of("circle"))
		})
	}
}

func TestATagWithALookOfItsOwnKeepsItWhateverItDoes(t *testing.T) {
	button := ctl(dom.Button, 100, 20, "value", "50")
	dom.SetBehaviour(button.Node, dom.Range)

	assert.Empty(t, paintOne(button).of("circle"), "a button given a range is still a button")
}

func TestThePointerIsOverThePartsOfAnElementDrawnAsARange(t *testing.T) {
	input := ctl(dom.Input, 100, 20, "type", "range", "value", "50")
	drawn := like(input, dom.Range)

	for _, x := range []float32{20, 60, 108} {
		at := geom.V2(x, 20)
		assert.Equal(t, ControlPartsAt(input, geom.V2(10, 10), at), ControlPartsAt(drawn, geom.V2(10, 10), at))
	}
	assert.Equal(t, dom.PartHover, ControlPartsAt(drawn, geom.V2(10, 10), geom.V2(60, 20)), "over its thumb")

	drawn.Style.Appearance = computed.AppearanceNone
	assert.Zero(t, ControlPartsAt(drawn, geom.V2(10, 10), geom.V2(60, 20)), "it has no thumb of the engine's")
}

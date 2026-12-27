package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// variablePage is an outer box holding an inner one, in a Document given opts.
type variablePage struct {
	doc          *ui.Document
	outer, inner *ui.Node
}

func newVariablePage(opts ...ui.DocumentOption) *variablePage {
	inner := html.Div(ui.Class("inner"))
	outer := html.Div(
		ui.Class("outer"),
		inner,
	)
	doc := usual.Document(opts...)
	doc.Body().Append(outer)

	p := &variablePage{doc: doc, outer: outer, inner: inner}
	p.lay()

	return p
}

func (p *variablePage) lay() { p.doc.Layout(geom.V2(640, 400)) }

func (p *variablePage) computed(n *ui.Node, name string) string {
	value, _ := css.ComputedValue(p.doc, n, name)

	return value
}

func sheetOf(given ...style.Ruleset) ui.DocumentOption {
	return ui.Defaults(style.Sheet("test", given...))
}

func outer() selector.Selector { return selector.Class("outer") }
func inner() selector.Selector { return selector.Class("inner") }

func TestAVariableIsItsFirstValueUntilSomethingSetsIt(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	tone := style.Custom("tone", style.Hex("#ffce76"))

	p := newVariablePage(sheetOf(
		style.Rule(inner(), style.Width(style.Var(gap)), style.Color(style.Var(tone))),
	))

	assert.InDelta(t, 12, p.inner.Box().W, 0.01)
	assert.Equal(t, "#ffce76", p.computed(p.inner, "color"))
	assert.Empty(t, p.doc.Warnings())
}

func TestAVariableSetInARuleReachesEverythingBelow(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Set(gap, style.Px(40))),
		style.Rule(inner(), style.Width(style.Var(gap))),
	))

	assert.InDelta(t, 40, p.inner.Box().W, 0.01)
}

func TestAVariableOfAProgramsSheetStandsWithTheTextOnes(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	inGo := ui.Styles(style.Sheet("mine",
		style.Rule(outer(), style.Set(gap, style.Px(40))),
		style.Rule(inner(), style.Width(style.Var(gap))),
	))
	asText := css.CSS(".outer { --gap: 50px }")

	assert.InDelta(t, 40, newVariablePage(inGo).inner.Box().W, 0.01)
	assert.InDelta(t, 40, newVariablePage(asText, inGo).inner.Box().W, 0.01, "the later of the two")
	assert.InDelta(t, 50, newVariablePage(inGo, asText).inner.Box().W, 0.01)
	assert.InDelta(t, 40, newVariablePage(inGo, asText, inGo).inner.Box().W, 0.01)
}

func TestAVariableInTheFontWinsOverATextBeforeIt(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	inEms := ui.Styles(style.Sheet("mine",
		style.Rule(outer(), style.FontSize(style.Px(10)), style.Set(gap, style.Em(3))),
		style.Rule(inner(), style.Width(style.Var(gap))),
	))
	asText := css.CSS(".outer { --gap: 50px }")

	assert.InDelta(t, 30, newVariablePage(asText, inEms).inner.Box().W, 0.01)
	assert.InDelta(t, 50, newVariablePage(inEms, asText).inner.Box().W, 0.01)
}

func TestAnElementSetsAVariableOfItsOwnWhileItShows(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Set(gap, style.Px(40))),
		style.Rule(inner(), style.Width(style.Var(gap))),
	))

	ui.SetStyled(p.outer, style.Set(gap, style.Px(50)))
	p.lay()
	assert.InDelta(t, 50, p.inner.Box().W, 0.01)

	ui.SetStyled(p.outer, style.Set(gap, style.Px(60)))
	p.lay()
	assert.InDelta(t, 60, p.inner.Box().W, 0.01)
}

func TestAVariableIsSettledOnTheElementThatSetsIt(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(1))

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.FontSize(style.Px(10)), style.Set(gap, style.Em(2))),
		style.Rule(inner(), style.FontSize(style.Px(30)), style.Width(style.Var(gap))),
	))

	assert.InDelta(t, 20, p.inner.Box().W, 0.01, "2em of the outer's 10 pixels, not of the inner's 30")
	assert.Equal(t, "20px", p.computed(p.inner, "--gap"))
}

func TestAnElementReadsTheVariableItSetsInItsOwnFont(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(1))

	p := newVariablePage(sheetOf(
		style.Rule(inner(),
			style.FontSize(style.Px(10)),
			style.Set(gap, style.Em(2)),
			style.Width(style.Var(gap)),
		),
	))

	assert.InDelta(t, 20, p.inner.Box().W, 0.01)
}

// The cycle @property finds: the font's size is the variable's, whose em is the font's.
func TestAVariableInTheFontItGivesTheSizeOfIsInvalid(t *testing.T) {
	t.Parallel()
	size := style.Custom("size", style.Px(15))
	setInGo := style.Rule(inner(), style.Set(size, style.Em(2)))
	readInGo := style.Rule(inner(), style.FontSize(style.Var(size)))
	named := style.Rule(selector.Class("never"), style.Width(style.Var(size)))

	for name, opts := range map[string][]ui.DocumentOption{
		"both in Go":              {sheetOf(setInGo, readInGo)},
		"set in Go, read in text": {sheetOf(setInGo), css.CSS(".inner { font-size: var(--size) }")},
		"set in text, read in Go": {sheetOf(readInGo), css.CSS(".inner { --size: 2em }")},
		"both in text":            {sheetOf(named), css.CSS(".inner { --size: 2em; font-size: var(--size) }")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newVariablePage(opts...)

			assert.Equal(t, "16px", p.computed(p.inner, "font-size"), "the outer's")
			assert.Equal(t, "15px", p.computed(p.inner, "--size"), "the inherited one")
		})
	}
}

func TestASheetAndGoShareAVariable(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	readInGo := style.Rule(inner(), style.Width(style.Var(gap)))

	for name, c := range map[string]struct {
		opts []ui.DocumentOption
		want float32
	}{
		"a sheet reads the first value": {[]ui.DocumentOption{
			sheetOf(style.Rule(selector.Class("never"), style.Width(style.Var(gap)))),
			css.CSS(".inner { width: var(--gap) }"),
		}, 12},
		"a sheet reads what Go set": {[]ui.DocumentOption{
			sheetOf(style.Rule(outer(), style.Set(gap, style.Px(40)))),
			css.CSS(".inner { width: var(--gap) }"),
		}, 40},
		"Go reads what a sheet set": {[]ui.DocumentOption{
			sheetOf(readInGo),
			css.CSS(".outer { --gap: 50px }"),
		}, 50},
		"a sheet's text is settled where it is set": {[]ui.DocumentOption{
			sheetOf(readInGo),
			css.CSS(".outer { font-size: 10px; --gap: 2em } .inner { font-size: 30px }"),
		}, 20},
		"a sheet's text through another variable": {[]ui.DocumentOption{
			sheetOf(readInGo),
			css.CSS(".outer { --other: 33px; --gap: var(--other) } .inner { --other: 1px }"),
		}, 33},
		"text of another kind leaves the inherited one": {[]ui.DocumentOption{
			sheetOf(style.Rule(outer(), style.Set(gap, style.Px(40))), readInGo),
			css.CSS(".inner { --gap: #ff0000 }"),
		}, 40},
		"a sheet's text on the element beside a typed one": {[]ui.DocumentOption{
			sheetOf(style.Rule(outer(), style.Set(gap, style.Px(40))), readInGo),
			css.CSS(".outer { --other: 7px }"),
		}, 40},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newVariablePage(c.opts...)

			assert.InDelta(t, c.want, p.inner.Box().W, 0.01)
			assert.Empty(t, p.doc.Warnings())
		})
	}
}

// A value that does not blend flips halfway, and is a value of Go on both sides.
func TestAVariableThatDoesNotBlendFlips(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))

	for name, text := range map[string]string{
		"an animation": ".outer.moving { animation: flip 1s linear both } " +
			"@keyframes flip { from { --gap: 60px } to { --gap: 50% } }",
		"a transition": ".outer { --gap: 60px; transition: --gap 1s linear allow-discrete } " +
			".outer.moving { --gap: 50% }",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newVariablePage(sheetOf(style.Rule(inner(), style.Width(style.Var(gap)))), css.CSS(text))
			w := p.frames()
			w.RunFrames(1)
			half := p.outer.Box().W / 2

			p.outer.AddClass("moving")
			w.RunFrames(15)
			assert.InDelta(t, 60, p.inner.Box().W, 0.01, "before the half")
			w.RunFrames(30)
			assert.InDelta(t, half, p.inner.Box().W, 0.01, "after it")
			w.RunFrames(60)
			assert.InDelta(t, half, p.inner.Box().W, 0.01, "once done")
		})
	}
}

func TestAStyleQueryReadsAVariable(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	tone := style.Custom("tone", style.Hex("#ff0000"))
	set := sheetOf(style.Rule(outer(), style.Set(gap, style.Px(40)), style.Set(tone, style.Hex("#00ff00"))))

	for query, want := range map[string]float32{
		"style(--gap: 40px)":            33,
		"style(--gap: 12px)":            9,
		"style(--gap > 30px)":           33,
		"style(--gap)":                  33,
		"style(--tone: rgb(0, 255, 0))": 33,
	} {
		t.Run(query, func(t *testing.T) {
			t.Parallel()
			p := newVariablePage(set, css.CSS(".inner { height: 9px } @container "+query+" { .inner { height: 33px } }"))

			assert.InDelta(t, want, p.inner.Box().H, 0.01)
		})
	}
}

// A variable no rule names is learned from the element that names it.
func TestAVariableOnlyAnElementNamesIsReadInASheetsText(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	p := newVariablePage(css.CSS(".outer { font-size: 10px; --gap: 2em } .inner { font-size: 30px }"))

	ui.SetStyled(p.inner, style.Width(style.Var(gap)))
	p.lay()

	assert.InDelta(t, 20, p.inner.Box().W, 0.01)
}

func TestTheVariableOfAProgramWinsOverASheetsProperty(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))

	p := newVariablePage(
		sheetOf(style.Rule(inner(), style.Width(style.Var(gap)))),
		css.CSS(`@property --gap { syntax: "<color>"; inherits: false; initial-value: red } .outer { --gap: 30px }`),
	)

	assert.InDelta(t, 30, p.inner.Box().W, 0.01)
	require.Len(t, p.doc.Warnings(), 1)
	require.ErrorContains(t, p.doc.Warnings()[0], "--gap")

	err := css.RegisterProperty(p.doc, css.PropertyDefinition{
		Name:    "--gap",
		Syntax:  "<number>",
		Initial: "1",
	})
	assert.ErrorContains(t, err, "--gap")
}

func TestOfTwoKindsUnderOneNameTheFirstLearnedKeepsIt(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	tone := style.Custom("gap", style.Hex("#ff0000"))

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Set(gap, style.Px(40))),
		style.Rule(inner(),
			style.Set(tone, style.Hex("#00ff00")),
			style.Width(style.Var(gap)),
			style.Color(style.Var(tone)),
		),
	))

	assert.InDelta(t, 40, p.inner.Box().W, 0.01)
	assert.Equal(t, "#ff0000", p.computed(p.inner, "color"), "its own first value")
	require.Len(t, p.doc.Warnings(), 1)
	assert.ErrorContains(t, p.doc.Warnings()[0], "--gap")
}

func TestTwoVariablesOfOneNameAndKindAreOne(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	again := style.Custom("gap", style.Px(30))

	p := newVariablePage(
		sheetOf(
			style.Rule(outer(), style.Height(style.Var(gap))),
			style.Rule(inner(), style.Width(style.Var(again))),
		),
		css.CSS(".inner { height: var(--gap) }"),
	)

	assert.InDelta(t, 12, p.inner.Box().W, 0.01, "the first value of the first learned")
	assert.InDelta(t, 12, p.inner.Box().H, 0.01, "as a sheet reads it")
	assert.Empty(t, p.doc.Warnings())
}

func TestAPropertyRefusesAVariablesValueAsItsOwn(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Set(gap, style.Px(-5))),
		style.Rule(inner(),
			style.Width(style.Var(gap)),
			style.MarginLeft(style.Var(gap)),
		),
	))

	assert.Equal(t, "-5px", p.computed(p.inner, "margin-left"), "a margin takes it")
	assert.InDelta(t, p.outer.Box().W+5, p.inner.Box().W, 0.01, "a width does not, and is auto")
}

func TestCurrentColorInAVariableIsTheReaders(t *testing.T) {
	t.Parallel()
	tone := style.Custom("tone", style.Hex("#ff0000"))

	p := newVariablePage(sheetOf(
		style.Rule(outer(), style.Color(style.Hex("#111111")), style.Set(tone, style.CurrentColor)),
		style.Rule(inner(), style.Color(style.Hex("#222222")), style.BackgroundColor(style.Var(tone))),
	))

	assert.Equal(t, "#222222", p.computed(p.inner, "background-color"))
}

// frames is p in a window of its own, whose frames run.
func (p *variablePage) frames() *world.World {
	win := platform.NewWindow(platform.Size(640, 400))
	win.Add(p.doc)

	return ember.New().AddEntities(win)
}

func TestAnEqualValueStylesNothingBelowAgain(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(12))
	p := newVariablePage(sheetOf(style.Rule(inner(), style.Width(style.Var(gap)))))
	w := p.frames()
	ui.SetStyled(p.outer, style.Set(gap, style.Px(50)))
	w.RunFrames(2)

	ui.SetStyled(p.outer, style.Set(gap, style.Px(50)), style.Opacity(0.5))
	w.RunFrames(1)
	assert.Equal(t, 1, p.doc.Costs().Restyled, "the outer alone")

	ui.SetStyled(p.outer, style.Set(gap, style.Px(51)))
	w.RunFrames(1)
	assert.Equal(t, 2, p.doc.Costs().Restyled, "the inner reads it")
}

func TestAVariableMovesInATransitionAndAnAnimation(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(0))
	width := style.Rule(inner(), style.Width(style.Var(gap)))

	for name, text := range map[string]string{
		"a transition": ".outer { transition: --gap 1s linear }",
		"an animation": ".outer.moving { animation: grow 1s linear } @keyframes grow { to { --gap: 100px } }",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newVariablePage(sheetOf(width), css.CSS(text))
			w := p.frames()
			w.RunFrames(1)

			if name == "a transition" {
				ui.SetStyled(p.outer, style.Set(gap, style.Px(100)))
			} else {
				p.outer.AddClass("moving")
			}
			w.RunFrames(30)

			assert.InDelta(t, 50, p.inner.Box().W, 10)
		})
	}
}

// A variable that follows another is that one wherever it is read, until something sets
// it, in Go or in a sheet.
func TestAVariableFollowsAnotherUntilItIsSet(t *testing.T) {
	t.Parallel()
	all := style.Custom("test-all-color", style.Hex("#0000ff"))
	buttons := style.CustomFrom("test-button-color", all)
	primary := style.CustomFrom("test-primary-color", buttons)

	for name, c := range map[string]struct {
		above []style.Given
		sheet string
		want  string
	}{
		"nothing set":      {want: "#0000ff"},
		"the one followed": {above: []style.Given{style.Set(all, style.Hex("#ff0000"))}, want: "#ff0000"},
		"the one between":  {above: []style.Given{style.Set(buttons, style.Hex("#ffd700"))}, want: "#ffd700"},
		"both": {
			above: []style.Given{
				style.Set(primary, style.Hex("#808080")),
				style.Set(all, style.Hex("#ff0000")),
			},
			want: "#808080",
		},
		"followed, a sheet's": {sheet: ".above { --test-all-color: #ff0000 }", want: "#ff0000"},
		"itself, a sheet's":   {sheet: ".above { --test-primary-color: #808080 }", want: "#808080"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			reader := html.Div(ui.Styled(style.BackgroundColor(style.Var(primary))))
			above := html.Div(ui.Class("above"), ui.Styled(c.above...), reader)
			doc := usual.Document(css.CSS(c.sheet))
			doc.Body().Append(above)
			doc.Layout(geom.V2(640, 400))

			got, _ := css.ComputedValue(doc, reader, "background-color")
			assert.Equal(t, c.want, got)

			ui.SetStyled(above, style.Set(primary, style.Hex("#123456")))
			doc.Layout(geom.V2(640, 400))
			got, _ = css.ComputedValue(doc, reader, "background-color")
			assert.Equal(t, "#123456", got, "set while the page shows")
		})
	}
}

// A variable set to another's value has the one that other has on the element, wherever
// that comes from, for the element and what it holds.
func TestAVariableIsSetFromAnother(t *testing.T) {
	t.Parallel()
	source := style.Custom("test-source-color", style.Hex("#0000ff"))
	follower := style.CustomFrom("test-source-follower", source)
	cell := style.Custom("test-cell-color", style.Hex("#808080"))
	red := style.Hex("#ff0000")

	for name, c := range map[string]struct {
		above, row []style.Given
		sheet      string
		want       string
	}{
		"its first value": {
			row:  []style.Given{style.SetFrom(cell, source)},
			want: "#0000ff",
		},
		"set above": {
			above: []style.Given{style.Set(source, red)},
			row:   []style.Given{style.SetFrom(cell, source)},
			want:  "#ff0000",
		},
		"set on the element, after": {
			row:  []style.Given{style.SetFrom(cell, source), style.Set(source, red)},
			want: "#ff0000",
		},
		"by one that follows it": {
			above: []style.Given{style.Set(source, red)},
			row:   []style.Given{style.SetFrom(cell, follower)},
			want:  "#ff0000",
		},
		"by a sheet above": {
			row:   []style.Given{style.SetFrom(cell, source)},
			sheet: ".above { --test-source-color: #ff0000 }",
			want:  "#ff0000",
		},
		"by a sheet on the element": {
			row:   []style.Given{style.SetFrom(cell, source)},
			sheet: ".row { --test-source-color: #ff0000 }",
			want:  "#ff0000",
		},
		"by a sheet that reads another": {
			above: []style.Given{style.Set(source, red)},
			row:   []style.Given{style.SetFrom(cell, source)},
			sheet: ".row { --test-other: var(--test-cell-color); --test-late: var(--test-other) }",
			want:  "#ff0000",
		},
		"then set itself": {
			row:  []style.Given{style.SetFrom(cell, source), style.Set(cell, red)},
			want: "#ff0000",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			reader := html.Div(ui.Styled(style.BackgroundColor(style.Var(cell))))
			row := html.Div(ui.Class("row"), ui.Styled(c.row...), reader)
			above := html.Div(ui.Class("above"), ui.Styled(c.above...), row)
			doc := usual.Document(css.CSS(c.sheet))
			doc.Body().Append(above)
			doc.Layout(geom.V2(640, 400))

			got, _ := css.ComputedValue(doc, reader, "background-color")
			assert.Equal(t, c.want, got)
		})
	}
}

func TestWhatIsSetFromAVariableFollowsItsChanges(t *testing.T) {
	t.Parallel()
	source := style.Custom("test-moving-color", style.Hex("#0000ff"))
	cell := style.Custom("test-moved-color", style.Hex("#808080"))
	reader := html.Div(ui.Styled(style.BackgroundColor(style.Var(cell))))
	row := html.Div(ui.Styled(style.SetFrom(cell, source)), reader)
	above := html.Div(row)
	doc := usual.Document()
	doc.Body().Append(above)
	doc.Layout(geom.V2(640, 400))

	for _, want := range []string{"#ff0000", "#123456"} {
		ui.SetStyled(above, style.Set(source, style.Hex(want)))
		doc.Layout(geom.V2(640, 400))

		got, _ := css.ComputedValue(doc, reader, "background-color")
		assert.Equal(t, want, got)
	}
}

// Variables set from one another in a circle keep what they have above the element, their
// first value when nothing sets them there, whoever closes the circle.
func TestVariablesSetFromOneAnotherInACircleKeepWhatTheyInherit(t *testing.T) {
	t.Parallel()
	one := style.Custom("test-circle-one", style.Hex("#0000ff"))
	two := style.Custom("test-circle-two", style.Hex("#00ff00"))
	out := style.Custom("test-circle-out", style.Hex("#808080"))

	for name, c := range map[string]struct {
		above, circle []style.Given
		sheet         string
		one, two, out string
	}{
		"nothing above": {
			circle: []style.Given{style.SetFrom(one, two), style.SetFrom(two, one), style.SetFrom(out, one)},
			one:    "#0000ff",
			two:    "#00ff00",
			out:    "#0000ff",
		},
		"one set above": {
			above:  []style.Given{style.Set(one, style.Hex("#ff0000"))},
			circle: []style.Given{style.SetFrom(one, two), style.SetFrom(two, one), style.SetFrom(out, one)},
			one:    "#ff0000",
			two:    "#00ff00",
			out:    "#ff0000",
		},
		"itself": {
			circle: []style.Given{style.SetFrom(one, one)},
			one:    "#0000ff",
			two:    "#00ff00",
			out:    "#808080",
		},
		"closed by a sheet": {
			circle: []style.Given{style.SetFrom(one, two), style.SetFrom(out, one)},
			sheet:  ".circle { --test-circle-two: var(--test-circle-one) }",
			one:    "#0000ff",
			two:    "#00ff00",
			out:    "#0000ff",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			reading := func(v *style.Variable[style.AnyColor]) *ui.Node {
				return html.Div(ui.Styled(style.BackgroundColor(style.Var(v))))
			}
			ones, twos, outs := reading(one), reading(two), reading(out)
			circle := html.Div(ui.Class("circle"), ui.Styled(c.circle...), ones, twos, outs)
			doc := usual.Document(css.CSS(c.sheet))
			doc.Body().Append(html.Div(ui.Styled(c.above...), circle))
			doc.Layout(geom.V2(640, 400))

			for reader, want := range map[*ui.Node]string{ones: c.one, twos: c.two, outs: c.out} {
				got, _ := css.ComputedValue(doc, reader, "background-color")
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTheElementsSetFromAVariableShareTheirStyle(t *testing.T) {
	t.Parallel()
	source := style.Custom("test-shared-source", style.Hex("#0000ff"))
	cell := style.Custom("test-shared-cell", style.Hex("#808080"))
	selected := style.New(style.SetFrom(cell, source))
	painted := style.New(style.BackgroundColor(style.Var(cell)))
	rows := html.Div(ui.Styled(style.Set(source, style.Hex("#ff0000"))))
	for range 3 {
		rows.Append(html.Div(ui.DefaultStyle(selected), html.Div(ui.DefaultStyle(painted))))
	}
	doc := usual.Document()
	doc.Body().Append(rows)
	doc.Layout(geom.V2(640, 400))

	first, last := rows.Children()[0], rows.Children()[2]
	assert.Same(t, dom.Data(first).Style, dom.Data(last).Style)
	assert.Same(t, dom.Data(first.Children()[0]).Style, dom.Data(last.Children()[0]).Style)
}

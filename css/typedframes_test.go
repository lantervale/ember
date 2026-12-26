package css_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// heldAt is the animation of set held at share of its one second.
func heldAt(set style.KeyframeSet, share float32) style.Group {
	return style.Animation(style.AnimationPart{
		Keyframes: set,
		Duration:  1,
		Delay:     -share,
		Easing:    style.Easing{Kind: style.Linear},
		Paused:    true,
	})
}

// running is a sheet whose boxes run set, held at share, and that holds what it is given.
func running(set style.KeyframeSet, share float32, held ...style.KeyframeSet) style.Stylesheet {
	rule := style.Rule(selector.Class("box"), heldAt(set, share))

	return style.Sheet("running", rule).WithKeyframes(held...)
}

// shownBy is what a box shows of the property in a Document given options.
func shownBy(property string, options ...ui.DocumentOption) (string, *ui.Document) {
	box := html.Div(ui.Class("box"))
	doc := usual.Document(options...)
	doc.Body().Append(box)
	doc.Layout(geom.V2(400, 300))
	shown, _ := css.ComputedValue(doc, box, property)

	return shown, doc
}

// The frames of a sheet written in Go move an element as those of its text do, and the
// text the sheet is written as holds them again.
func TestTheFramesOfASheetInGoRunAsThoseOfItsText(t *testing.T) {
	t.Parallel()
	frames := []style.Keyframe{
		style.Frame(0, style.Opacity(0), style.Width(style.Px(100))),
		style.Frame(0.5, style.Opacity(1)).Eased(style.Steps(2, style.JumpEnd)),
		style.Frame(1, style.Opacity(0.2), style.Width(style.Px(300))).Composed(style.ComposeAdd),
	}
	text := `{
	0% { opacity: 0; width: 100px }
	50% { opacity: 1; animation-timing-function: steps(2) }
	100% { opacity: 0.2; width: 300px; animation-composition: add }
}`

	for name, written := range map[string]string{
		"pulse":     "pulse",
		"two words": `"two words"`,
	} {
		for _, share := range []float32{0, 0.25, 0.6, 0.8} {
			set := style.Keyframes(name, frames...)
			inGo := running(set, share, set)
			asText := ui.Styles(running(set, share))
			read, warns := cascade.Prepare(inGo)
			require.Empty(t, warns)

			for _, property := range []string{"opacity", "width"} {
				want, _ := shownBy(property, css.CSS("@keyframes "+written+" "+text), asText)
				got, doc := shownBy(property, ui.Styles(inGo))
				copied, second := shownBy(property, css.CSS(css.SheetText(read)))

				assert.Equal(t, want, got, "%s of %s at %v", property, name, share)
				assert.Equal(t, want, copied, css.SheetText(read))
				assert.Empty(t, doc.Warnings())
				assert.Empty(t, second.Warnings())
			}
		}
	}
}

func fadingTo(opacity float64) style.KeyframeSet {
	return style.Keyframes("fade",
		style.Frame(0, style.Opacity(opacity)),
		style.Frame(1, style.Opacity(opacity)),
	)
}

func TestTheLastSetOfANameIsRun(t *testing.T) {
	t.Parallel()
	first, second := fadingTo(0.25), fadingTo(0.75)
	holding := func(set style.KeyframeSet) style.Stylesheet {
		return style.Sheet("holding").WithKeyframes(set)
	}

	for name, options := range map[string][]ui.DocumentOption{
		"in one sheet":     {ui.Styles(running(first, 0.5, first, second))},
		"in a later sheet": {ui.Styles(running(first, 0.5, first), holding(second))},
		"after a text":     {css.CSS("@keyframes fade { 0%, 100% { opacity: 0 } }"), ui.Styles(running(first, 0.5, second))},
		"over a default":   {ui.Defaults(holding(first)), ui.Styles(running(first, 0.5, second))},
		"of a default":     {ui.Defaults(holding(second)), ui.Styles(running(first, 0.5))},
	} {
		got, doc := shownBy("opacity", options...)

		assert.Equal(t, "0.75", got, name)
		assert.Empty(t, doc.Warnings(), name)
	}
}

// What no keyframe can set is left out with a warning, and the rest of the set runs.
func TestASheetDropsWhatAKeyframeCannotSet(t *testing.T) {
	t.Parallel()
	half := style.Opacity(0.5)

	for said, frame := range map[string]style.Keyframe{
		"!important in a keyframe is ignored, as in Chrome: width dropped": style.Frame(
			0, half, rules.Important(style.Width(style.Px(1))),
		),
		"animation-play-state does not animate in a keyframe": style.Frame(
			0, half, style.Animation(style.AnimationPart{})[7],
		),
		"width does not take -1px": style.Frame(0, half, style.Width(style.Px(-1))),
		"animation-timing-function does not take steps(0)": style.Frame(
			0, half,
		).Eased(style.Steps(0, style.JumpEnd)),
	} {
		set := style.Keyframes("fade", frame, style.Frame(1, half))

		got, doc := shownBy("opacity", ui.Styles(running(set, 0.5, set)))

		assert.Equal(t, "0.5", got, said)
		assert.Equal(t, []error{rules.Warning{File: "running", Msg: said}}, doc.Warnings())
	}
}

func TestASheetDropsAFrameThatStandsNowhere(t *testing.T) {
	t.Parallel()

	for said, offset := range map[string]float32{
		"@keyframes fade: a frame stands at -0.5, not from 0 to 1; frame dropped": -0.5,
		"@keyframes fade: a frame stands at 1.5, not from 0 to 1; frame dropped":  1.5,
		"@keyframes fade: a frame stands at NaN, not from 0 to 1; frame dropped":  float32(math.NaN()),
	} {
		set := style.Keyframes("fade",
			style.Frame(0, style.Opacity(0.5)),
			style.Frame(offset, style.Opacity(0)),
			style.Frame(1, style.Opacity(0.5)),
		)

		got, doc := shownBy("opacity", ui.Styles(running(set, 0.5, set)))

		assert.Equal(t, "0.5", got, said)
		assert.Equal(t, []error{rules.Warning{File: "running", Msg: said}}, doc.Warnings())
	}
}

func TestASetWithNoNameIsDropped(t *testing.T) {
	t.Parallel()
	nameless := style.Keyframes("", style.Frame(0, style.Opacity(0)))

	got, doc := shownBy("opacity", ui.Styles(running(nameless, 0.5, nameless)))

	assert.Equal(t, "1", got)
	assert.Equal(t, []error{rules.Warning{
		File: "running",
		Msg:  "@keyframes: a set has no name, so no animation can run it; set dropped",
	}}, doc.Warnings())
}

// An animation whose frames no sheet holds runs nothing: that is said once for its name,
// and not of a page, whose sheets may name what they like.
func TestAnAnimationWhoseFramesNoSheetHoldsIsSaid(t *testing.T) {
	t.Parallel()
	sheet := running(fadingTo(0.5), 0.5)

	got, doc := shownBy("opacity", ui.Styles(sheet))
	assert.Equal(t, "1", got)
	doc.Body().Append(html.Span(ui.Class("box")))
	doc.Layout(geom.V2(400, 300))

	assert.Equal(t, []error{rules.Warning{
		File: "<div.box> animation",
		Msg:  `no sheet holds the keyframes "fade", so the animation runs nothing`,
	}}, doc.Warnings())

	_, page := shownBy("opacity", ui.BrowserSheets(), ui.Styles(sheet))
	assert.Empty(t, page.Warnings())
}

// A sheet in Go edited rule by rule keeps its frames.
func TestASheetInGoKeepsItsFramesWhenARuleIsAdded(t *testing.T) {
	t.Parallel()
	set := fadingTo(0.5)
	_, doc := shownBy("opacity", ui.Styles(running(set, 0.5, set)))
	sheet := doc.StyleSheets()[0]

	require.NoError(t, css.InsertRule(sheet, 0, ".box { width: 7px }"))
	doc.Layout(geom.V2(400, 300))
	box := doc.Body().Children()[0]
	opacity, _ := css.ComputedValue(doc, box, "opacity")
	width, _ := css.ComputedValue(doc, box, "width")

	assert.Equal(t, "0.5", opacity)
	assert.Equal(t, "7px", width)
	assert.Empty(t, doc.Warnings())
}

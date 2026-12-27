package css_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func transitions() map[string]style.Group {
	return map[string]style.Group{
		"transition: none": style.Transition(),
		"transition: all 0.3s": style.Transition(
			style.TransitionPart{Duration: 0.3},
		),
		"transition: opacity 0.3s ease-out": style.Transition(
			style.TransitionPart{Property: "opacity", Duration: 0.3, Easing: style.Easing{Kind: style.EaseOut}},
		),
		"transition: border-radius 1s linear, --glow 0.06s": style.Transition(
			style.TransitionPart{Property: "border-radius", Duration: 1, Easing: style.Easing{Kind: style.Linear}},
			style.TransitionPart{Property: "--glow", Duration: 0.06},
		),
		"transition: margin-inline-start 2s cubic-bezier(0.1, -0.5, 0.2, 1.5)," +
			" color 1s steps(3, jump-start)": style.Transition(
			style.TransitionPart{
				Property: "margin-inline-start",
				Duration: 2,
				Easing:   style.Bezier(0.1, -0.5, 0.2, 1.5),
			},
			style.TransitionPart{Property: "color", Duration: 1, Easing: style.Steps(3, style.JumpStart)},
		),
	}
}

// A transition written in Go gives each longhand what the shorthand's text gives it.
func TestATransitionWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	for text, group := range transitions() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.ParseInline(text)
			require.Empty(t, warns)
			require.Len(t, written, 1)
			require.Len(t, group, 5)

			for _, declaration := range group {
				value, read := declaration.Specified()
				writtenValue, _ := written[0].SpecifiedFor(declaration.Name())

				assert.True(t, read, declaration.Name())
				assert.Equal(t, writtenValue, value, declaration.Name())
			}
		})
	}
}

// The text a transition written in Go is copied as reads back as the same one.
func TestATransitionWrittenInGoIsWrittenInText(t *testing.T) {
	t.Parallel()

	for text, group := range transitions() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			inGo, warns := cascade.SheetOf("sheet", style.Rule(selector.Tag("p"), group))
			require.Empty(t, warns)
			said, err := css.RuleText(inGo.Rules[0].Rule)
			require.NoError(t, err)

			copied, copyWarns := css.Parse("sheet", said)
			inText, _ := css.Parse("sheet", "p { "+text+" }")

			require.Empty(t, copyWarns, said)
			for _, declaration := range group {
				name := declaration.Name()
				assert.Equal(t, computedUnder(inText, name), computedUnder(copied, name), said)
				assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name))
			}
		})
	}
}

// A transition a sheet cannot run is dropped whole, as its text is: its property alone
// dropped would leave the initial one, all, and move everything.
func TestASheetDropsATransitionItCannotRunWhole(t *testing.T) {
	t.Parallel()

	second := func(property string) style.TransitionPart {
		return style.TransitionPart{Property: property, Duration: 1}
	}
	eased := func(easing style.Easing) style.TransitionPart {
		return style.TransitionPart{Property: "opacity", Duration: 1, Easing: easing}
	}
	notANumber, infinite := math.NaN(), math.Inf(1)

	for said, parts := range map[string][]style.TransitionPart{
		"transition-property does not take opacity, colour; colour: did you mean color?": {
			second("opacity"),
			second("colour"),
		},
		"transition-property does not take Opacity; Opacity: did you mean opacity?": {second("Opacity")},
		"transition-property does not take opacity, none":                           {second("opacity"), second("none")},
		"transition-duration does not take -1s":                                     {{Duration: -1}},
		"transition-duration does not take calc(NaN * 1s)":                          {{Duration: float32(notANumber)}},
		"transition-duration does not take calc(infinity * 1s)": {
			{Duration: float32(infinite)},
		},
		"transition-timing-function does not take cubic-bezier(2, 0, 1, 1)": {eased(style.Bezier(2, 0, 1, 1))},
		"transition-timing-function does not take cubic-bezier(0, NaN, 1, 1)": {
			eased(style.Bezier(0, notANumber, 1, 1)),
		},
		"transition-timing-function does not take cubic-bezier(-0.5, 0, 1, 1)": {
			eased(style.Bezier(-0.5, 0, 1, 1)),
		},
		"transition-timing-function does not take cubic-bezier(0, infinity, 1, 1)": {
			eased(style.Bezier(0, infinite, 1, 1)),
		},
		"transition-timing-function does not take steps(0)":            {eased(style.Steps(0, style.JumpEnd))},
		"transition-timing-function does not take steps(1, jump-none)": {eased(style.Steps(1, style.JumpNone))},
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			rule := style.Rule(
				selector.Any(),
				style.Transition(style.TransitionPart{Property: "color", Duration: 2}),
				style.Opacity(0.5),
				style.Transition(parts...),
			)

			sheet, warns := cascade.SheetOf("sheet", rule)

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Equal(t, []string{
				"transition-property",
				"transition-duration",
				"transition-timing-function",
				"transition-delay",
				"transition-behavior",
				"opacity",
			}, namesOf(sheet.Rules[0].Declarations()), "the transition before it stays")
		})
	}
}

func namesOf(declarations []rules.Declaration) []string {
	names := make([]string, len(declarations))
	for i, declaration := range declarations {
		names[i] = declaration.Name()
	}

	return names
}

// A transition written in Go moves what it names, and nothing else, by its easing.
func TestATransitionWrittenInGoMovesItsProperty(t *testing.T) {
	t.Parallel()
	sheet := style.Sheet("sheet",
		style.Rule(
			selector.Class("box"),
			style.Opacity(1),
			style.Width(style.Px(100)),
			style.Transition(style.TransitionPart{
				Property: "opacity",
				Duration: 1,
				Easing:   style.Easing{Kind: style.Linear},
			}),
		),
		style.Rule(
			selector.Class("out"),
			style.Opacity(0),
			style.Width(style.Px(300)),
		),
	)
	box := html.Div(ui.Class("box"))
	doc := usual.Document(ui.Styles(sheet))
	doc.Body().Append(box)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	box.AddClass("out")
	w.RunFrames(1)
	require.True(t, doc.SeekTransition(box, "opacity", 0.5))
	w.RunFrames(1)

	opacity, _ := css.ComputedValue(doc, box, "opacity")
	width, _ := css.ComputedValue(doc, box, "width")
	moved, err := strconv.ParseFloat(opacity, 64)
	require.NoError(t, err, opacity)
	assert.InDelta(t, 0.5, moved, 0.03)
	assert.Equal(t, "300px", width)
	assert.Empty(t, doc.Warnings())
}

// An element's own transition with a name nothing moves by is dropped whole too.
func TestAnElementsTransitionItCannotRunMovesNothing(t *testing.T) {
	t.Parallel()
	box := html.Div(ui.Styled(
		style.Opacity(1),
		style.Width(style.Px(100)),
		style.Transition(
			style.TransitionPart{Property: "colour", Duration: 1},
			style.TransitionPart{Property: "opacity", Duration: 1},
		),
	))
	doc := usual.Document()
	doc.Body().Append(box)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	ui.SetStyled(box, style.Opacity(0), style.Width(style.Px(300)))
	w.RunFrames(1)

	assert.Empty(t, doc.TransitionsOf(box))
	assert.Equal(t, []error{rules.Warning{
		File: "<div> style",
		Msg:  "transition-property does not take colour, opacity; colour: did you mean color?",
	}}, doc.Warnings())
}

// A longhand read from a text and given to an element alone is kept, with the numbers a
// duration does not take where it is none.
func TestALonghandOfTimesGivenAloneIsKept(t *testing.T) {
	t.Parallel()

	for property, value := range map[string]string{
		"transition-property":       "opacity",
		"transition-delay":          "-0.5s",
		"animation-delay":           "-2s",
		"animation-iteration-count": "infinite",
	} {
		t.Run(property, func(t *testing.T) {
			t.Parallel()
			alone, warns := css.ParseInline(property + ": " + value)
			require.Empty(t, warns)
			box := html.Div(ui.Styled(alone[0]))
			doc := usual.Document()
			doc.Body().Append(box)
			doc.Layout(geom.V2(400, 300))

			got, _ := css.ComputedValue(doc, box, property)

			assert.Equal(t, value, got)
			assert.Empty(t, doc.Warnings())
		})
	}
}

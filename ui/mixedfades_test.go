package ui_test

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/ui"
)

// mixedDeclarations read the element's colour in an expression, each its own way.
//
//nolint:gochecknoglobals // the cases of two tests
var mixedDeclarations = []string{
	"background-color: color-mix(in srgb, currentcolor 50%, white)",
	"background-color: rgb(from currentcolor g r b)",
	"background-image: linear-gradient(currentcolor, white)",
	"background-image: radial-gradient(color-mix(in srgb, currentcolor, red) 1em, currentcolor 3em)",
	"border-top-color: color-mix(in oklab, currentcolor, transparent)",
	"border-image-source: linear-gradient(currentcolor, red)",
	"outline-color: color-mix(in srgb, currentcolor, blue)",
	"box-shadow: 1px 2px 3px color-mix(in srgb, currentcolor, blue), 0 0 1em currentcolor",
	"text-shadow: 1px 1px color-mix(in srgb, currentcolor, blue)",
	"filter: drop-shadow(1px 1px color-mix(in srgb, currentcolor, blue))",
	"mask-image: linear-gradient(currentcolor, transparent)",
	"list-style-image: linear-gradient(currentcolor, red)",
	"caret-color: color-mix(in srgb, currentcolor, blue)",
	"text-decoration: underline color-mix(in srgb, currentcolor, blue)",
	"text-emphasis-color: color-mix(in srgb, currentcolor, blue)",
	"-webkit-text-fill-color: color-mix(in srgb, currentcolor, blue)",
	"-webkit-text-stroke-color: color-mix(in srgb, currentcolor, blue)",
	"column-rule-color: color-mix(in srgb, currentcolor, blue)",
	"scrollbar-color: color-mix(in srgb, currentcolor, blue) color-mix(in srgb, currentcolor, red)",
}

// What an element has of its colour in an expression is, at each moment of a fade, what it
// would have if that were its colour: on the element that fades, on one that inherits it, in a
// keyframe, and where the value itself is inherited.
func TestAMixOfCurrentColourFollowsAFade(t *testing.T) {
	ways := []string{
		"#n { D; animation: FADE; }",
		"#up { animation: FADE; } #n { D; }",
		"#up { animation: FADE; } #n { animation: kept 1s -0.5s paused; }",
		"#n { animation: FADE, kept 1s -0.5s paused; }",
		"#up { animation: FADE; } #n { animation: kept 1s -0.5s paused, grows 1s -0.5s paused; }",
		"#up { D; animation: FADE; } #n { font-style: italic; }",
		"#up { D; animation: FADE; } #n { all: inherit; animation: none; }",
		"#up { --d: currentcolor; animation: FADE; } #n { D; font-size: 20px; }",
		"#up { animation: FADE; } #n { D; animation: grows 1s -0.5s paused; }",
		"#up { animation: FADE; } #n { color: color-mix(in srgb, currentcolor, red); D; }",
	}
	const faded, unfaded = "rgb(50, 100, 30)", "rgb(9, 9, 9)"
	shown := func(declaration, way, color, animation string) *computed.Computed {
		where := "#up"
		if strings.Contains(way, "#n { D; animation: FADE") || strings.Contains(way, "#n { animation: FADE") {
			where = "#n"
		}
		sheet := where + " { color: " + color + "; }\n" +
			strings.NewReplacer("D;", declaration+";", "FADE", animation).Replace(way) + `
			@keyframes fades { from, to { color: ` + faded + `; } }
			@keyframes kept { from, to { ` + declaration + `; } }
			@keyframes grows { from { font-size: 10px; } to { font-size: 30px; } }
		`
		n := html.P(ui.ID("n"), ui.Text("text"))
		l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), css.CSS(sheet)}, html.Div(ui.ID("up"), n))
		l.frames(3)
		style := dom.Data(n).Shown.Clone()
		style.Animations = nil

		return style
	}

	for _, declaration := range mixedDeclarations {
		for _, way := range ways {
			t.Run(fmt.Sprint(declaration, " | ", way), func(t *testing.T) {
				want := shown(declaration, way, faded, "none")
				still := shown(declaration, way, unfaded, "none")
				got := shown(declaration, way, unfaded, "fades 1s linear -0.5s paused")

				require.NotEmpty(t, apart("", reflect.ValueOf(want), reflect.ValueOf(still)), "the colour is seen")
				assert.Empty(t, apart("", reflect.ValueOf(want), reflect.ValueOf(got)))
			})
		}
	}
}

// Whatever property reads the element's colour in an expression, it follows: each that takes
// one of these values, on an element whose colour comes from one that fades.
func TestEveryMixOfCurrentColourFollowsAFade(t *testing.T) {
	const mix = "color-mix(in srgb, currentcolor, blue)"
	values := []string{
		mix,
		"linear-gradient(currentcolor, red)",
		"image(currentcolor)",
		"cross-fade(linear-gradient(currentcolor, red), linear-gradient(red, " + mix + "))",
		"1px 1px 2px " + mix,
		"drop-shadow(1px 1px " + mix + ")",
		mix + " " + mix,
	}
	var said []string
	for _, property := range properties.Order {
		for _, value := range values {
			said = append(said, property+": "+value)
		}
	}
	shown := func(color, animation string) []*computed.Computed {
		up := html.Div(ui.ID("up"))
		for _, declaration := range said {
			up.Append(html.P(ui.Attr("style", declaration)))
		}
		l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), css.CSS(`
			#up { color: ` + color + `; animation: ` + animation + `; }
			@keyframes fades { from, to { color: rgb(50, 100, 30); } }
		`)}, up)
		l.frames(3)
		var styles []*computed.Computed
		for _, n := range up.Children() {
			styles = append(styles, dom.Data(n).Shown)
		}

		return styles
	}

	want := shown("rgb(50, 100, 30)", "none")
	plain := shown("rgb(9, 9, 9)", "none")
	got := shown("rgb(9, 9, 9)", "fades 1s linear -0.5s paused")

	seen := map[string]bool{}
	for i, declaration := range said {
		property, _, _ := strings.Cut(declaration, ":")
		if want[i].MixesCurrent != 0 {
			seen[property] = true
			assert.NotEmpty(t, apart("", reflect.ValueOf(want[i]), reflect.ValueOf(plain[i])), declaration)
		}
		assert.Empty(t, apart("", reflect.ValueOf(want[i]), reflect.ValueOf(got[i])), declaration)
	}
	assert.Greater(t, len(seen), 20, "properties that mix")
}

// unseen are the fields that say how a style was reached, the animations' own among them;
// the lists of rule colours, of which only the first is drawn, held apart; and the Fades of
// a composed picture, which keeps the colour of before a fade, as its address says.
//
//nolint:gochecknoglobals // the fields' names
var unseen = []string{"Reads", "ColorInherited", "AnimationLists", "ColumnRuleColors", "RowRuleColors", "Fades"}

// apart is the first field two values differ in, a float by more than a colour's rounding,
// "" for none, those unseen left out.
func apart(at string, a, b reflect.Value) string {
	switch a.Kind() { //nolint:exhaustive // the others compare whole
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return differs(at, a.IsNil() == b.IsNil())
		}

		return apart(at, a.Elem(), b.Elem())
	case reflect.Struct:
		for i := range a.NumField() {
			field := a.Type().Field(i)
			if !field.IsExported() || slices.Contains(unseen, field.Name) {
				continue
			}
			if found := apart(at+"."+field.Name, a.Field(i), b.Field(i)); found != "" {
				return found
			}
		}

		return ""
	case reflect.Slice:
		if a.Len() != b.Len() {
			return differs(at, false)
		}
		for i := range a.Len() {
			if found := apart(fmt.Sprint(at, "[", i, "]"), a.Index(i), b.Index(i)); found != "" {
				return found
			}
		}

		return ""
	case reflect.Float32, reflect.Float64:
		return differs(at, math.Abs(a.Float()-b.Float()) < 1e-5 || a.Float() == b.Float())
	case reflect.String:
		composed := computed.IsFadeAddress(a.String()) && computed.IsFadeAddress(b.String())

		return differs(at, composed || a.String() == b.String())
	default:
		return differs(at, reflect.DeepEqual(a.Interface(), b.Interface()))
	}
}

func differs(at string, same bool) string {
	if same {
		return ""
	}

	return at
}

// The picture of a cross-fade() anywhere but a background is composed once, under an address
// of its own: a fade does not have another composed at each frame.
func TestAComposedPictureStaysThroughAFade(t *testing.T) {
	n := html.P()
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), css.CSS(`
		p {
			border-image-source: image(currentcolor);
			background: linear-gradient(currentcolor, red);
			animation: fades 1s linear;
		}
		@keyframes fades { from { color: blue; } to { color: green; } }
	`)}, n)
	l.frames(10)

	of := dom.Data(n)
	assert.True(t, computed.IsFadeAddress(of.Style.BorderImage.Source))
	assert.Equal(t, of.Style.BorderImage.Source, of.Shown.BorderImage.Source)
	assert.NotEqual(t, of.Style.BackgroundImages, of.Shown.BackgroundImages)
}

// A colour that stands still for some frames, by its steps, a pause or keyframes alike, is in
// the mix at each of them.
func TestAMixHoldsAColourThatStandsStillInItsFade(t *testing.T) {
	for _, fade := range []string{
		"transition: color 0.5s steps(4)",
		"animation: fades 0.5s steps(3)",
		"animation: holds 0.5s linear",
		"animation: fades 10s linear -1s paused",
		"animation: fades 0.3s linear both",
	} {
		t.Run(fade, func(t *testing.T) {
			mixed := html.P(ui.Class("mixed"))
			taking := html.Div(ui.Class("taking"))
			mixed.Append(taking)
			page := html.Div(html.Div(ui.Class("up"), mixed))
			l := liveDocWith(t, []ui.DocumentOption{css.CSS(`
				.up { color: rgb(0, 0, 0); }
				.on .up { color: rgb(200, 100, 0); ` + fade + `; }
				.mixed { background-color: rgb(from currentcolor r g b); }
				.taking { background-color: inherit; }
				@keyframes fades { from { color: rgb(0, 0, 90); } to { color: rgb(0, 200, 90); } }
				@keyframes holds { 20%, 80% { color: rgb(0, 200, 90); } }
			`)}, page)
			l.frames(3)
			page.AddClass("on")

			for frame := range 40 {
				l.frames(1)
				for _, n := range []*ui.Node{mixed, taking} {
					style := dom.Data(n).Shown
					far := apart("", reflect.ValueOf(style.Color), reflect.ValueOf(style.Background))
					assert.Empty(t, far, "frame %d", frame)
				}
			}
		})
	}
}

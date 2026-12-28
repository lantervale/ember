package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// grown is a box whose width and height change under the declarations text, with what
// moves for it.
func grown(t *testing.T, text string, args ...ui.Arg) (*ui.Document, *ui.Node, []string) {
	t.Helper()
	doc := usual.Document(css.CSS(
		".card { width: 10px; height: 10px; transition-duration: 1s; " + text + " }" +
			" .card.big { width: 110px; height: 110px }",
	))
	card := html.Div(append(args, ui.Class("card"))...)
	doc.Body().Append(card)
	window := platform.NewWindow(platform.Size(320, 200))
	window.Add(doc)
	world := ember.New().AddEntities(window)
	world.RunFrames(1)

	card.AddClass("big")
	world.RunFrames(1)

	var moving []string
	for _, running := range doc.TransitionsOf(card) {
		moving = append(moving, running.Property)
	}

	return doc, card, moving
}

// The values and what they read back as are those of the web platform tests
// css/css-transitions/parsing/transition-property-valid.html and -computed.html.
func TestATransitionKeepsANameNoPropertyHas(t *testing.T) {
	both := []string{"height", "width"}

	for text, want := range map[string]struct {
		reads  string
		moving []string
	}{
		"transition-property: one":                       {reads: "one"},
		"transition-property: one-two-three":             {reads: "one-two-three"},
		"transition-property: one, two, three":           {reads: "one, two, three"},
		"transition-property: ONE, WIDTH":                {reads: "ONE, width", moving: []string{"width"}},
		"transition-property: ALL, INVALID, SYNTAX, SRC": {reads: "all, INVALID, SYNTAX, SRC", moving: both},
		"transition-property: one, height":               {reads: "one, height", moving: []string{"height"}},
		"transition-property: width, all":                {reads: "width, all", moving: both},
		"transition: one 1s linear":                      {reads: "one"},
		"transition: one 1s, width 1s":                   {reads: "one, width", moving: []string{"width"}},
		"--p: one; transition-property: var(--p)":        {reads: "one"},
		"--p: one; transition: var(--p) 1s":              {reads: "one"},
	} {
		t.Run(text, func(t *testing.T) {
			doc, card, moving := grown(t, text)

			reads, _ := css.ComputedValue(doc, card, "transition-property")
			assert.Equal(t, want.reads, reads)
			assert.Equal(t, want.moving, moving)
		})
	}
}

// A script reads the specified value back as Chrome writes it.
func TestASpecifiedTransitionNameKeepsItsCase(t *testing.T) {
	for text, want := range map[string]string{
		"ALL, INVALID, Width , --Own": "all, INVALID, width, --Own",
		"One":                         "One",
		"NONE":                        "none",
		"INHERIT":                     "inherit",
		"Revert-Layer":                "revert-layer",
	} {
		declared, warns := css.ParseInline("transition-property: "+text, css.Browser())

		require.Empty(t, warns, text)
		require.Len(t, declared, 1, text)
		assert.Equal(t, want, css.SpecifiedOf(declared[0]), text)
	}
}

// A list takes no none, and no word that stands for a whole value
// (transition-property-invalid.html).
func TestATransitionRefusesTheWordsOfAWholeValueInAList(t *testing.T) {
	for _, word := range []string{"none", "initial", "inherit", "unset", "revert", "revert-layer", "default"} {
		for _, text := range []string{
			"transition-property: top, " + word,
			"transition-property: " + word + ", top",
			"transition: top 1s, " + word + " 1s",
			"transition: " + word + " 1s, top 1s",
		} {
			declared, warns := css.ParseInline(text)

			assert.Empty(t, declared, text)
			assert.Len(t, warns, 1, text)
		}
	}

	for _, text := range []string{"one two three", "1, 2, 3", "default", `"one"`} {
		declared, _ := css.ParseInline("transition-property: " + text)

		assert.Empty(t, declared, text)
	}
}

// A name is most often a misspelt one: it is kept, and told.
func TestATransitionWarnsOfANameNoPropertyHas(t *testing.T) {
	for text, want := range map[string][]string{
		"transition-property: colour, width, Colr": {
			`style:1:22: transition-property: no property is named "colour", nothing moves by it`,
			`style:1:37: transition-property: no property is named "Colr", nothing moves by it`,
		},
		"transition: width 1s, colour 1s": {
			`style:1:23: transition: no property is named "colour", nothing moves by it`,
		},
		"transition-property: width, --x, all, inset-inline, margin": nil,
		"transition: none":    nil,
		"transition: inherit": nil,
	} {
		declared, warns := css.ParseInline(text)

		var said []string
		for _, warning := range warns {
			said = append(said, warning.Error())
		}
		require.NotEmpty(t, declared, text)
		assert.Equal(t, want, said, text)
	}
}

// A name read from a text is kept on an element too, given alone or as its style.
func TestAnElementKeepsATransitionNameNoPropertyHas(t *testing.T) {
	declared, _ := css.ParseInline("transition-property: one")
	require.Len(t, declared, 1)

	for name, given := range map[string]ui.Arg{
		"styled": ui.Styled(declared[0]),
		"style":  css.Style("transition-property: one"),
	} {
		t.Run(name, func(t *testing.T) {
			doc, card, moving := grown(t, "", given)

			reads, _ := css.ComputedValue(doc, card, "transition-property")
			assert.Equal(t, "one", reads)
			assert.Empty(t, moving)
		})
	}
}

// A browser's sheet is told nothing of such a name, as in Chrome: a page's script asks by
// the warnings whether a property takes a value.
func TestABrowsersTransitionNameIsNotWarnedOf(t *testing.T) {
	for _, text := range []string{"transition-property: one", "transition: one 1s"} {
		declared, warns := css.ParseInline(text, css.Browser())

		assert.Len(t, declared, 1, text)
		assert.Empty(t, warns, text)
	}
}

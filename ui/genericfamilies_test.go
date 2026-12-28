package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// A program names the faces the generic families and the initial family
// draw with; a generic it leaves out stays the engine's.
func TestTheGenericFamiliesDrawWithTheFacesTheProgramNames(t *testing.T) {
	text := "iiiiiiii"
	serif := html.Span(css.Style("font-family: serif"), ui.Text(text))
	sans := html.Span(css.Style("font-family: sans-serif"), ui.Text(text))
	initial := html.Span(css.Style("font-family: initial"), ui.Text(text))
	opts := []ui.DocumentOption{
		ui.GenericFamilies(ui.Families{
			Serif:   []string{"Times", "Go Mono"},
			Initial: []string{"Go Mono"},
		}),
	}
	l := liveDocWith(t, opts, html.P(serif), html.P(sans), html.P(initial))

	l.frames(1)

	mono := l.doc.BorderBox(serif).W
	assert.Greater(t, mono, l.doc.BorderBox(sans).W, "serif draws in Go Mono, wider than Go's i")
	assert.InDelta(t, mono, l.doc.BorderBox(initial).W, 0.01)
	family, _ := css.ComputedValue(l.doc, initial, "font-family")
	assert.Equal(t, `"Go Mono"`, family)
}

// Without the option every generic family is the engine's Go.
func TestTheGenericFamiliesAreGoByDefault(t *testing.T) {
	serif := html.Span(css.Style("font-family: serif"), ui.Text("iiii"))
	sans := html.Span(css.Style("font-family: sans-serif"), ui.Text("iiii"))
	l := liveDoc(t, html.P(serif), html.P(sans))

	l.frames(1)

	assert.InDelta(t, l.doc.BorderBox(sans).W, l.doc.BorderBox(serif).W, 0.01)
}

// A browser's page that names no family draws in the initial one.
func TestAPageThatNamesNoFamilyDrawsInTheInitialOne(t *testing.T) {
	p := html.P(ui.Text("text"))
	opts := []ui.DocumentOption{
		ui.BrowserSheets(),
		ui.GenericFamilies(ui.Families{Initial: []string{"Go Mono"}}),
	}
	l := liveDocWith(t, opts, p)

	l.frames(1)

	family, _ := css.ComputedValue(l.doc, p, "font-family")
	assert.Equal(t, `"Go Mono"`, family)
}

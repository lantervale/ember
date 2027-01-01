package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// TestTheResetButtonOfAnEmptySearch hides it in an app, as a search field's clear button, and
// leaves it in a page written for a browser, whose scripts would read the attribute.
func TestTheResetButtonOfAnEmptySearch(t *testing.T) {
	for _, test := range []struct {
		name string
		opts []ui.DocumentOption
		// hides is whether the button goes while the search is empty.
		hides bool
	}{
		{"an app", nil, true},
		{"a browser's page", []ui.DocumentOption{ui.BrowserSheets(), ui.ScrollingViewport()}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			search := html.Input(ui.Type("search"))
			clears := html.Button(ui.Type("reset"), ui.Text("Clear"))
			l := liveDocWith(t, test.opts, html.Form(search, clears))

			_, hidden := clears.Attr("hidden")
			assert.Equal(t, test.hides, hidden, "while the search is empty")

			l.doc.SetValue(search, "words")
			l.frames(2)

			_, hidden = clears.Attr("hidden")
			assert.False(t, hidden, "once it holds words")
		})
	}
}

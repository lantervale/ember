//go:build chrome

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestWhatStandsBeforeAFirstLetterAsInChrome puts something with no letter before the text of
// a block that styles its first letter: Chrome passes some, and takes no letter after others.
func TestWhatStandsBeforeAFirstLetterAsInChrome(t *testing.T) {
	styled := func(style string, args ...ui.Arg) *ui.Node {
		return html.Div(append(args, css.Style(style))...)
	}
	before := []*ui.Node{
		html.Div(),
		html.Div(ui.Text("  ")),
		html.Div(html.Div()),
		html.Div(styled("float: right", ui.Text("n"))),
		html.Div(html.Br()),
		html.P(),
		html.Ul(),
		html.Hr(),
		html.Br(),
		html.Span(),
		html.Span(html.Span()),
		html.Span(ui.Text(" ")),
		styled("height: 5px"),
		styled("display: none"),
		styled("display: contents"),
		styled("display: contents", html.Div()),
		styled("display: flow-root"),
		styled("display: flex"),
		styled("display: inline-block"),
		styled("float: right"),
		styled("position: absolute", ui.Text("n")),
	}
	d := usual.Document(css.CSS(`
		body { margin: 0; font: 16px/40px Go; }
		section { width: 420px; }
		section::first-letter { font-size: 32px; }
	`))
	for _, first := range before {
		d.Body().Append(html.Section(first, html.Span(ui.Text("Xe text"))))
	}

	uichrome.MatchScaled(t, d, geom.V2(500, 1600), 1)
}

// TestARubysAnnotationBeforeAFirstLetterAsInChrome measures the text after annotations, which
// is wider with a large first letter: Chrome passes an annotation without text.
func TestARubysAnnotationBeforeAFirstLetterAsInChrome(t *testing.T) {
	var texts []*ui.Node
	d := usual.Document(css.CSS(`
		section { font: 16px Go; }
		section::first-letter { font-size: 32px; }
	`))
	for _, first := range []*ui.Node{
		html.Rt(),
		html.Rt(ui.Text("n")),
		html.Rp(ui.Text("(")),
	} {
		text := html.Span(ui.Text("Xe text"))
		texts = append(texts, text)
		d.Body().Append(html.Section(html.Ruby(first, text)))
	}
	view := geom.V2(500, 400)
	d.Layout(view)

	srv, _ := uichrome.Serve(t, d, nil, 0)
	s := uichrome.Open(t, srv.URL, view, 1)
	var want []float32
	s.Eval(`document.fonts.ready.then(() => [...document.querySelectorAll("span")].map(
		text => text.getBoundingClientRect().width))`, &want)

	require.Len(t, want, len(texts))
	for i, text := range texts {
		assert.InDelta(t, want[i], d.BorderBox(text).W, 0.1, "text %d", i)
	}
}

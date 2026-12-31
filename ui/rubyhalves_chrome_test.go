//go:build chrome

package ui_test

import (
	"fmt"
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

// TestAVerticalAnnotationStandsToTheHalfPixelAsInChrome measures how far annotations stand from
// their bases in upright text, closer than the usual comparison, which forgives half a pixel:
// with sizes and lines of odd and even numbers of them.
func TestAVerticalAnnotationStandsToTheHalfPixelAsInChrome(t *testing.T) {
	var bases, annotations []*ui.Node
	var names []string
	d := usual.Document(css.CSS(`body { margin: 0; padding: 40px; }`))
	add := func(line string, base, size int, edges string) {
		text := html.Span(ui.Text("X"))
		annotation := html.Rt(
			css.Style(fmt.Sprintf("font-size: %dpx; %s", size, edges)),
			ui.Text("ab"),
		)
		d.Body().Append(html.Div(
			css.Style(fmt.Sprintf("font: %dpx Go; %s", base, line)),
			html.Ruby(text, annotation),
		))
		bases = append(bases, text)
		annotations = append(annotations, annotation)
		names = append(names, fmt.Sprintf("%s, %d on %d, %s", line, size, base, edges))
	}
	for _, line := range []string{
		"writing-mode: vertical-rl",
		"writing-mode: vertical-lr; line-height: 24px",
		"writing-mode: vertical-rl; ruby-position: under; line-height: 24px",
		"writing-mode: vertical-lr; ruby-position: under",
	} {
		for _, base := range []int{15, 16, 20} {
			for _, size := range []int{5, 9, 10} {
				add(line, base, size, "")
				add(line, base, size, "margin: 0 3px 0 7px")
			}
		}
	}
	view := geom.V2(400, 5000)
	d.Layout(view)

	srv, _ := uichrome.Serve(t, d, nil, 0)
	s := uichrome.Open(t, srv.URL, view, 1)
	var want []float32
	s.Eval(`document.fonts.ready.then(() => [...document.querySelectorAll("rt")].map(annotation => {
		const base = annotation.parentNode.querySelector("span");
		return annotation.getBoundingClientRect().x - base.getBoundingClientRect().x;
	}))`, &want)

	require.Len(t, want, len(annotations))
	for i, annotation := range annotations {
		got := d.BorderBox(annotation).X - d.BorderBox(bases[i]).X
		assert.InDelta(t, want[i], got, 0.1, names[i])
	}
}

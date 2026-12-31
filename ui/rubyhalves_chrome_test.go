//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAVerticalAnnotationStandsToTheHalfPixelAsInChrome measures where annotations stand in
// upright text and how wide their lines are, closer than the usual comparison, which forgives
// half a pixel: with sizes and lines of odd and even numbers of them, on text and on boxes, on
// displays of one device pixel a point and of two.
func TestAVerticalAnnotationStandsToTheHalfPixelAsInChrome(t *testing.T) {
	box := func(width string) *ui.Node {
		return html.Span(css.Style("display: inline-block; height: 20px; width: " + width))
	}
	bases := map[string]func() *ui.Node{
		"text":            func() *ui.Node { return html.Span(ui.Text("X")) },
		"an even box":     func() *ui.Node { return box("20px") },
		"an odd box":      func() *ui.Node { return box("21px") },
		"a box and text":  func() *ui.Node { return html.Span(box("31px"), ui.Text("X")) },
		"an empty inline": func() *ui.Node { return html.Span() },
	}
	for _, scale := range []float32{1, 2} {
		for name, base := range bases {
			t.Run(fmt.Sprintf("%s at %v", name, scale), func(t *testing.T) {
				holdAnnotationsToChrome(t, base, scale)
			})
		}
	}
}

// holdAnnotationsToChrome lays rubies of base out in upright lines, on a display of scale
// device pixels a point, and holds their annotations' places and their lines' widths to
// Chrome's.
func holdAnnotationsToChrome(t *testing.T, base func() *ui.Node, scale float32) {
	t.Helper()
	d := usual.Document(css.CSS(`body { margin: 0; padding: 40px; }`))
	var lines, annotations []*ui.Node
	var names []string
	for _, style := range []string{
		"writing-mode: vertical-rl",
		"writing-mode: vertical-lr; line-height: 24px",
		"writing-mode: vertical-rl; ruby-position: under; line-height: 24px",
		"writing-mode: vertical-lr; ruby-position: under",
	} {
		for _, size := range []string{"5px on 15px", "9px on 16px", "10px on 15px", "10px on 20px"} {
			for _, edges := range []string{"", "margin: 0 3px 0 7px"} {
				var small, large string
				_, err := fmt.Sscanf(size, "%s on %s", &small, &large)
				require.NoError(t, err)

				annotation := html.Rt(
					css.Style("font-size: "+small+"; "+edges),
					ui.Text("ab"),
				)
				line := html.Div(
					css.Style("font: "+large+" Go; "+style),
					html.Ruby(base(), annotation),
					ui.Text("Y"), // docs/05-ui/10-missing.md, Ruby: under an empty base alone
				)
				d.Body().Append(line)
				lines = append(lines, line)
				annotations = append(annotations, annotation)
				names = append(names, style+", "+size+", "+edges)
			}
		}
	}

	view := geom.V2(400, 3000)
	uitest.Scale(d, scale)
	d.Layout(view)

	out, err := uichrome.EvalScaled(d, view, scale, `return [...document.querySelectorAll("rt")].map(annotation => {
		const line = annotation.closest("div").getBoundingClientRect();
		return [annotation.getBoundingClientRect().x - line.x, line.width];
	})`)
	require.NoError(t, err)
	var want [][2]float32
	require.NoError(t, json.Unmarshal(out, &want))
	require.Len(t, want, len(lines))

	for i, line := range lines {
		of := d.BorderBox(line)
		assert.InDelta(t, want[i][0], d.BorderBox(annotations[i]).X-of.X, 0.1, "place, %s", names[i])
		assert.InDelta(t, want[i][1], of.W, 0.1, "line, %s", names[i])
	}
}

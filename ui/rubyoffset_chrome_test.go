//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestRelativeOffsetsInARubyAsInChrome moves an annotation, the ruby it is in and both, the
// annotation over its base, under it and without one.
func TestRelativeOffsetsInARubyAsInChrome(t *testing.T) {
	offsets := map[string]struct{ block, ruby, annotation string }{
		"an annotation up":           {annotation: "left: 10px; top: -30px"},
		"an annotation down":         {annotation: "top: 12px"},
		"an annotation by its end":   {annotation: "right: 6px; bottom: 9px"},
		"a share of the height":      {annotation: "top: 50%; left: 50%"},
		"a share of a known height":  {annotation: "top: 50%", block: "height: 40px"},
		"the ruby":                   {ruby: "left: 40px; top: 7px"},
		"the ruby and an annotation": {ruby: "left: 40px; top: 7px", annotation: "left: 10px; top: -30px"},
	}
	for name, offset := range offsets {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; padding: 60px 8px; font-size: 20px; }
				ruby, rt { position: relative; }
				rt { font-size: 10px; }
				.under { ruby-position: under; }
			`))
			for _, class := range []string{"over", "under"} {
				for _, base := range []ui.Arg{ui.Text("base"), nil} {
					ruby := html.Ruby(css.Style(offset.ruby))
					if base != nil {
						ruby = html.Ruby(css.Style(offset.ruby), base)
					}
					annotation := html.Rt(
						css.Style(offset.annotation),
						ui.Text("note"),
					)
					ruby.Append(annotation)
					d.Body().Append(html.Div(
						ui.Class(class),
						css.Style(offset.block),
						ui.Text("z "),
						ruby,
						html.Span(ui.Text("after")),
					))
				}
			}
			uichrome.MatchScaled(t, d, geom.V2(500, 500), 1)
		})
	}
}
